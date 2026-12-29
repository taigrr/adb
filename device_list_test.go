package adb

import (
	"context"
	"errors"
	"net/netip"
	"reflect"
	"testing"
)

func TestDevicesDiscovery(t *testing.T) {
	// Exercise the public command path with daemon chatter, CRLF, mixed
	// states, a malformed row, and extra device metadata.
	stdout := "* daemon not running; starting now at tcp:5037\r\n" +
		"* daemon started successfully\r\nList of devices attached\r\n\r\n" +
		"USB123\tdevice product:pixel model:Pixel transport_id:1\r\n" +
		"OFFLINE\toffline\r\nUNAUTHORIZED\tunauthorized\r\n" +
		"DENIED\tno permissions (user in plugdev group)\r\n" +
		"incomplete\r\n" +
		"192.0.2.1:5555\tdevice\r\n[2001:db8::1]:5556\toffline\r\n"
	client, argsFile := fakeADB(t, stdout, "", 0)
	devices, err := client.Devices(context.Background())
	if err != nil {
		t.Fatalf("Devices() error = %v", err)
	}
	want := []Device{
		{client: client, serial: "USB123", transport: USB, authorized: true},
		{client: client, serial: "OFFLINE", transport: USB},
		{client: client, serial: "UNAUTHORIZED", transport: USB},
		{client: client, serial: "DENIED", transport: USB},
		{
			client: client, serial: "192.0.2.1:5555", transport: Network, authorized: true,
			addr: netip.MustParseAddrPort("192.0.2.1:5555"), hasAddr: true,
		},
		{
			client: client, serial: "[2001:db8::1]:5556", transport: Network,
			addr: netip.MustParseAddrPort("[2001:db8::1]:5556"), hasAddr: true,
		},
	}
	if !reflect.DeepEqual(devices, want) {
		t.Fatalf("Devices() = %#v, want %#v", devices, want)
	}
	if got := readArgs(t, argsFile); !reflect.DeepEqual(got, []string{"devices"}) {
		t.Fatalf("Devices() args = %v", got)
	}
}

func TestDevicesEmpty(t *testing.T) {
	client, _ := fakeADB(t, "List of devices attached\n\n", "", 0)
	devices, err := client.Devices(context.Background())
	if err != nil || devices == nil || len(devices) != 0 {
		t.Fatalf("Devices() = %#v, %v; want non-nil empty slice and nil error", devices, err)
	}
}

func TestDevicesCommandFailure(t *testing.T) {
	// Partial stdout from a failed invocation must not become usable handles.
	client, argsFile := fakeADB(t, "List of devices attached\nUSB123\tdevice\n", "server unavailable\n", 1)
	devices, err := client.Devices(context.Background())
	if devices != nil || !errors.Is(err, ErrCommandFailed) {
		t.Fatalf("Devices() = %#v, %v; want nil, ErrCommandFailed", devices, err)
	}
	var commandErr *CommandError
	if !errors.As(err, &commandErr) {
		t.Fatalf("Devices() error = %T, want *CommandError", err)
	}
	if commandErr.Code != 1 || commandErr.Stderr != "server unavailable\n" ||
		!reflect.DeepEqual(commandErr.Args, []string{"devices"}) {
		t.Fatalf("Devices() command error = %#v", commandErr)
	}
	if got := readArgs(t, argsFile); !reflect.DeepEqual(got, []string{"devices"}) {
		t.Fatalf("Devices() args = %v", got)
	}
}
