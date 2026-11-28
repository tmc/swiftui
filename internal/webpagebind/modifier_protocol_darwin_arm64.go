//go:build darwin && arm64

package webpagebind

import "github.com/tmc/swiftgo/swiftruntime"

func (l *Library) Protocol(symbol string) (swiftruntime.Protocol, error) {
	rt, err := l.lib.Runtime()
	if err != nil {
		return swiftruntime.Protocol{}, err
	}
	return rt.ProtocolBySymbol(symbol)
}
