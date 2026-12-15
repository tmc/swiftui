//go:build darwin && arm64

package preview

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type metalCompileConfig struct {
	outPath          string
	absMetalPaths    []string
	includeDirs      []string
	virtualFiles     map[string][]byte
	deploymentTarget string
}

var (
	metalTCOnce sync.Once
	metalTCFP   string
)

func metalToolchainFingerprint() string {
	metalTCOnce.Do(func() {
		metalPath, err1 := exec.Command("xcrun", "-sdk", "macosx", "--find", "metal").Output()
		metallibPath, err2 := exec.Command("xcrun", "-sdk", "macosx", "--find", "metallib").Output()
		if err1 != nil || err2 != nil {
			metalTCFP = "metal-unknown"
			return
		}
		mp := strings.TrimSpace(string(metalPath))
		mlp := strings.TrimSpace(string(metallibPath))
		fp := mp + "\x00" + mlp
		if fi, err := os.Stat(mp); err == nil {
			fp = fmt.Sprintf("%s\x00%d\x00%d", fp, fi.ModTime().UnixNano(), fi.Size())
		}
		metalTCFP = fp
	})
	return metalTCFP
}

func metalMinOSVersion(ver string) string {
	v := strings.TrimSpace(ver)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if v == "" {
		return ""
	}
	if !strings.Contains(v, ".") {
		return v + ".0"
	}
	return v
}

func metalCompileArgs(cfg metalCompileConfig, origPath, srcPath, airPath string) []string {
	args := make([]string, 0, 12+2*len(cfg.includeDirs))
	args = append(args, "-sdk", "macosx", "metal", "-c")
	if minOS := metalMinOSVersion(cfg.deploymentTarget); minOS != "" {
		args = append(args, "-mmacosx-version-min="+minOS)
	}
	for _, dir := range cfg.includeDirs {
		args = append(args, "-I", dir)
	}
	if origDir := filepath.Dir(origPath); origDir != "" && origDir != filepath.Dir(srcPath) {
		args = append(args, "-I", origDir)
	}
	args = append(args, srcPath, "-o", airPath)
	return args
}

// compileMetallib compiles cfg.absMetalPaths into .air intermediates via
// "xcrun -sdk macosx metal -c" and links them into a single Metal library at
// cfg.outPath via "xcrun -sdk macosx metallib". Intermediates are written to a
// unique temporary directory and installed atomically with os.Rename.
func compileMetallib(cfg metalCompileConfig) error {
	if len(cfg.absMetalPaths) == 0 {
		return nil
	}
	outDir := filepath.Dir(cfg.outPath)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("preview: create metal cache dir: %w", err)
	}
	buildDir, err := os.MkdirTemp(outDir, ".metalbuild-*")
	if err != nil {
		return fmt.Errorf("preview: create metal build dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(buildDir) }()

	airPaths := make([]string, len(cfg.absMetalPaths))
	for i, origPath := range cfg.absMetalPaths {
		srcPath := origPath
		if data, ok := cfg.virtualFiles[origPath]; ok {
			vfsDir := filepath.Join(buildDir, "vfs", strconv.Itoa(i))
			if err := os.MkdirAll(vfsDir, 0o755); err != nil {
				return fmt.Errorf("preview: create virtual metal dir: %w", err)
			}
			srcPath = filepath.Join(vfsDir, filepath.Base(origPath))
			if err := os.WriteFile(srcPath, data, 0o644); err != nil {
				return fmt.Errorf("preview: write virtual metal file %q: %w", origPath, err)
			}
		}
		airPath := filepath.Join(buildDir, fmt.Sprintf("m%d.air", i))
		args := metalCompileArgs(cfg, origPath, srcPath, airPath)
		cmd := exec.Command("xcrun", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return formatToolError("metal", err, out)
		}
		airPaths[i] = airPath
	}

	tmpMetallib := filepath.Join(buildDir, filepath.Base(cfg.outPath))
	linkArgs := make([]string, 0, len(airPaths)+5)
	linkArgs = append(linkArgs, "-sdk", "macosx", "metallib")
	linkArgs = append(linkArgs, airPaths...)
	linkArgs = append(linkArgs, "-o", tmpMetallib)
	linkCmd := exec.Command("xcrun", linkArgs...)
	if out, err := linkCmd.CombinedOutput(); err != nil {
		return formatToolError("metallib", err, out)
	}

	if err := os.Rename(tmpMetallib, cfg.outPath); err != nil {
		return fmt.Errorf("preview: install metallib: %w", err)
	}
	return nil
}

// shaderLibraryShimSource generates an in-memory Swift shim that routes
// ShaderLibrary.default, ShaderLibrary.<name>(...), and fallback
// ShaderLibrary.bundle(...) lookups to the compiled preview metallib.
func shaderLibraryShimSource(metallibPath string) string {
	return fmt.Sprintf(`import Foundation
import SwiftUI

@available(macOS 14.0, *)
@dynamicMemberLookup
public struct ShaderLibrary: Equatable, @unchecked Sendable {
    private let underlying: SwiftUI.ShaderLibrary

    private static func previewMetallibURL() -> Foundation.URL {
        let baked = %q
        if FileManager.default.fileExists(atPath: baked) {
            return Foundation.URL(fileURLWithPath: baked)
        }
        if let env = ProcessInfo.processInfo.environment["SWIFTPREVIEW_METALLIB"], !env.isEmpty {
            return Foundation.URL(fileURLWithPath: env)
        }
        return Foundation.URL(fileURLWithPath: baked)
    }

    public static var `+"`default`"+`: SwiftUI.ShaderLibrary {
        SwiftUI.ShaderLibrary(url: previewMetallibURL())
    }

    public static func bundle(_ bundle: Foundation.Bundle) -> SwiftUI.ShaderLibrary {
        if bundle.url(forResource: "default", withExtension: "metallib") != nil {
            return SwiftUI.ShaderLibrary.bundle(bundle)
        }
        return `+"`default`"+`
    }

    public init(data: Foundation.Data) {
        self.underlying = SwiftUI.ShaderLibrary(data: data)
    }

    public init(url: Foundation.URL) {
        self.underlying = SwiftUI.ShaderLibrary(url: url)
    }

    public static subscript(dynamicMember name: Swift.String) -> SwiftUI.ShaderFunction {
        `+"`default`"+`[dynamicMember: name]
    }

    public subscript(dynamicMember name: Swift.String) -> SwiftUI.ShaderFunction {
        underlying[dynamicMember: name]
    }
}
`, metallibPath)
}
