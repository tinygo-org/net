package net

import (
	"net/netip"
	"testing"
)

type bindRecorder struct {
	nopNetdev
	bound netip.AddrPort
}

func (b *bindRecorder) Socket(domain int, stype int, protocol int) (int, error) { return 1, nil }
func (b *bindRecorder) Listen(sockfd int, backlog int) error                    { return nil }
func (b *bindRecorder) Bind(sockfd int, ip netip.AddrPort) error {
	b.bound = ip
	return nil
}

func TestBindUnspecifiedAddr(t *testing.T) {
	old := netdev
	defer func() { netdev = old }()

	tests := []struct {
		name string
		bind func() error
		want netip.AddrPort
	}{
		{"Listen :80", func() error { _, err := Listen("tcp", ":80"); return err }, netip.MustParseAddrPort("0.0.0.0:80")},
		{"ListenTCP nil IP", func() error { _, err := ListenTCP("tcp", &TCPAddr{Port: 81}); return err }, netip.MustParseAddrPort("0.0.0.0:81")},
		{"ListenUDP nil IP", func() error { _, err := ListenUDP("udp", &UDPAddr{Port: 82}); return err }, netip.MustParseAddrPort("0.0.0.0:82")},
		{"ListenTCP with IP", func() error {
			_, err := ListenTCP("tcp", &TCPAddr{IP: IPv4(10, 0, 0, 2).To4(), Port: 83})
			return err
		}, netip.MustParseAddrPort("10.0.0.2:83")},
	}
	for _, tt := range tests {
		rec := &bindRecorder{}
		netdev = rec
		if err := tt.bind(); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if rec.bound != tt.want {
			t.Errorf("%s: Bind got %v, want %v", tt.name, rec.bound, tt.want)
		}
	}
}
