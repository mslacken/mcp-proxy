package cmdline

import (
	"reflect"
	"testing"
)

func TestParseServerAndPort(t *testing.T) {
	testCases := []struct {
		name          string
		serverAddr    string
		expectedHost  string
		expectedPort  int
		expectError   bool
		expectedError string
	}{
		{
			name:         "empty string",
			serverAddr:   "",
			expectedHost: "",
			expectedPort: 0,
			expectError:  false,
		},
		{
			name:         "host only",
			serverAddr:   "localhost",
			expectedHost: "localhost",
			expectedPort: 0,
			expectError:  false,
		},
		{
			name:         "host and port",
			serverAddr:   "localhost:8080",
			expectedHost: "localhost",
			expectedPort: 8080,
			expectError:  false,
		},
		{
			name:         "host with scheme",
			serverAddr:   "http://localhost",
			expectedHost: "localhost",
			expectedPort: 0,
			expectError:  false,
		},
		{
			name:         "host with scheme and port",
			serverAddr:   "http://localhost:8080",
			expectedHost: "localhost",
			expectedPort: 8080,
			expectError:  false,
		},
		{
			name:          "invalid port",
			serverAddr:    "localhost:abc",
			expectError:   true,
			expectedError: "invalid port 'abc' in server address: strconv.Atoi: parsing \"abc\": invalid syntax",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			host, port, err := ParseServerAndPort(tc.serverAddr)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected an error, but got none")
				} else if err.Error() != tc.expectedError {
					t.Errorf("expected error '%s', but got '%s'", tc.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if host != tc.expectedHost {
					t.Errorf("expected host '%s', but got '%s'", tc.expectedHost, host)
				}
				if port != tc.expectedPort {
					t.Errorf("expected port %d, but got %d", tc.expectedPort, port)
				}
			}
		})
	}
}

func TestParseCmd(t *testing.T) {
	testCases := []struct {
		name          string
		cmd           string
		expectedArgs  []string
		expectError   bool
		expectedError string
	}{
		{
			name:         "simple command",
			cmd:          "ls -l /tmp",
			expectedArgs: []string{"ls", "-l", "/tmp"},
			expectError:  false,
		},
		{
			name:         "single quotes",
			cmd:          "echo 'hello world'",
			expectedArgs: []string{"echo", "hello world"},
			expectError:  false,
		},
		{
			name:         "double quotes",
			cmd:          `echo "hello world"`,
			expectedArgs: []string{"echo", "hello world"},
			expectError:  false,
		},
		{
			name:         "mixed quotes",
			cmd:          `echo "hello 'world'"`,
			expectedArgs: []string{"echo", "hello 'world'"},
			expectError:  false,
		},
		{
			name:         "mixed quotes 2",
			cmd:          `echo 'hello "world"'`,
			expectedArgs: []string{"echo", "hello \"world\""},
			expectError:  false,
		},
		{
			name:          "unterminated single quote",
			cmd:           "echo 'hello",
			expectError:   true,
			expectedError: "unterminated single quote",
		},
		{
			name:          "unterminated double quote",
			cmd:           `echo "hello`,
			expectError:   true,
			expectedError: "unterminated double quote",
		},
		{
			name:         "leading/trailing whitespace",
			cmd:          "  ls -l  ",
			expectedArgs: []string{"ls", "-l"},
			expectError:  false,
		},
		{
			name:         "empty string",
			cmd:          "",
			expectedArgs: []string{},
			expectError:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			args, err := ParseCmd(tc.cmd)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected an error, but got none")
				} else if err.Error() != tc.expectedError {
					t.Errorf("expected error '%s', but got '%s'", tc.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(args) == 0 && len(tc.expectedArgs) == 0 {
					// This is fine for empty string case
				} else if !reflect.DeepEqual(args, tc.expectedArgs) {
					t.Errorf("expected args %v, but got %v", tc.expectedArgs, args)
				}
			}
		})
	}
}
