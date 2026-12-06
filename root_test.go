package adb

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRootStatus(t *testing.T) {
	commands := []struct {
		name       string
		call       func(Device, context.Context) (bool, error)
		already    string
		restarting string
		opposite   string
	}{
		{"root", Device.Root, "adbd is already running as root\n", "restarting adbd as root\n", "restarting adbd as non root\n"},
		{"unroot", Device.Unroot, "adbd not running as root\n", "restarting adbd as non root\n", "restarting adbd as root\n"},
	}
	for _, command := range commands {
		t.Run(command.name, func(t *testing.T) {
			tests := []struct {
				name    string
				stdout  string
				stderr  string
				code    int
				want    bool
				wantErr error
			}{
				{name: "already stdout", stdout: command.already, want: true},
				{name: "already stderr", stderr: command.already, want: true},
				{name: "restarting stdout", stdout: command.restarting, want: true},
				{name: "restarting stderr", stderr: command.restarting, want: true},
				{name: "opposite status", stdout: command.opposite},
				{name: "empty output"},
				{name: "production build refusal", stdout: "adbd cannot run as root in production builds\n"},
				{name: "transport failure overrides success", stdout: command.already, stderr: "error: device not found\n", code: 1, wantErr: ErrDeviceNotFound},
			}
			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					client, argsFile := fakeADB(t, test.stdout, test.stderr, test.code)
					got, err := command.call(client.Device("SERIAL123"), context.Background())
					if got != test.want || !errors.Is(err, test.wantErr) {
						t.Fatalf("%s() = (%v, %v), want (%v, %v)", command.name, got, err, test.want, test.wantErr)
					}
					wantArgs := []string{"-s", "SERIAL123", command.name}
					if args := readArgs(t, argsFile); !reflect.DeepEqual(args, wantArgs) {
						t.Fatalf("args = %q, want %q", args, wantArgs)
					}
					if test.wantErr != nil {
						var commandErr *CommandError
						if !errors.As(err, &commandErr) || commandErr.Code != test.code || commandErr.Stderr != test.stderr || !reflect.DeepEqual(commandErr.Args, wantArgs) {
							t.Fatalf("error lost command diagnostics: %#v", err)
						}
					}
				})
			}
		})
	}
}
