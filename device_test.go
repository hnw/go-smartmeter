package smartmeter

import (
	"bufio"
	"errors"
	"io"
	"testing"
	"time"
)

func TestScanTimeout(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		channel              string
		deviceOpts, scanOpts []Option
		want                 time.Duration
	}{
		{"full scan", "", nil, nil, 120 * time.Second},
		{"single channel", "33", nil, nil, 10 * time.Second},
		{"device timeout", "", []Option{Timeout(30 * time.Second)}, nil, 30 * time.Second},
		{"scan override", "", []Option{Timeout(30 * time.Second)}, []Option{Timeout(45 * time.Second)}, 45 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &Device{
				ID: "id", Password: "password", Channel: tc.channel,
				options:   tc.deviceOpts,
				writer:    bufio.NewWriter(io.Discard),
				inputChan: make(chan string, 2),
			}
			d.inputChan <- "OK" // SKSETRBID
			d.inputChan <- "OK" // SKSETPWD
			close(d.inputChan)

			// Inspect SKSCAN after all options have been applied, before I/O.
			stop := errors.New("stop before scan")
			check := func(target interface{}) error {
				if got := target.(*query).timeout; got != tc.want {
					t.Errorf("timeout = %v, want %v", got, tc.want)
				}
				return stop
			}
			if err := d.Scan(append(tc.scanOpts, check)...); !errors.Is(err, stop) {
				t.Fatalf("unexpected Scan result: %v", err)
			}
		})
	}
}

func TestGetIPAddrFromMacAddr(t *testing.T) {
	const mac = "0011223344556677"
	const want = "FE80:0000:0000:0000:0211:2233:4455:6677"
	for _, tc := range []struct {
		name  string
		lines []string
	}{
		{"without echo", []string{want}},
		{"with echo", []string{"SKLL64 " + mac, want}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &Device{
				macAddr:   mac,
				writer:    bufio.NewWriter(io.Discard),
				inputChan: make(chan string, len(tc.lines)),
			}
			for _, line := range tc.lines {
				d.inputChan <- line
			}
			close(d.inputChan)

			got, err := d.getIPAddrFromMacAddr()
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("address = %q, want %q", got, want)
			}
		})
	}
}
