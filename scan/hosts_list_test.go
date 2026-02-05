package scan_test

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"testing"

	"pragprog.com/rggo/cobra/pscan/scan"
)

func TestAdd(t *testing.T) {
	testCases := []struct {
		name      string
		host      string
		expectLen int
		expectErr error
	}{
		{"Add new host", "host_2", 2, nil},
		{"Add exists host", "host_1", 1, scan.ErrExists},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			hl := &scan.HostList{}
			hl.Hosts = append(hl.Hosts, "host_1")
			err := hl.Add(tc.host)
			if tc.expectErr != nil {
				if errors.Unwrap(err) != tc.expectErr {
					t.Errorf("Expected error: %s, Got: %s", tc.expectErr, errors.Unwrap(err))
				}
			} else if err != nil {
				t.Fatalf("Unexpected error %s", err)
			}
			if tc.expectLen != len(hl.Hosts) {
				t.Errorf("Expected length %d, Got %d", tc.expectLen, len(hl.Hosts))
			}
			i := len(hl.Hosts) - 1
			if hl.Hosts[i] != tc.host {
				t.Errorf("Expected host name %s, Got %s", tc.host, hl.Hosts[1])
			}
		})
	}
}

func TestRemove(t *testing.T) {
	testCases := []struct {
		name      string
		host      string
		expectLen int
		expectErr error
	}{
		{"Remove unexists host", "host_2", 1, scan.ErrNoExists},
		{"Remove host", "host_1", 0, nil},
	}
	for _, tc := range testCases {
		hl := &scan.HostList{}
		hl.Hosts = append(hl.Hosts, "host_1")
		err := hl.Remove(tc.host)
		if tc.expectErr != nil {
			if tc.expectErr != errors.Unwrap(err) {
				t.Errorf("Expected error %s, Got %s", tc.expectErr, errors.Unwrap(err))
			}
		} else if err != nil {
			t.Fatalf("Unexpected error %s", err)
			if len(hl.Hosts) != 0 {
				t.Errorf("Host %s should be deleted", tc.host)
			}
		}
	}
}

func TestSaveLoad(t *testing.T) {
	hlGold := &scan.HostList{}
	hlCheck := &scan.HostList{}
	f, err := os.CreateTemp(".", "")
	if err != nil {
		t.Fatalf("Error creating temporary file: %s", err)
	}
	defer os.Remove(f.Name())
	f.Close()
	for i := range 10 {
		hlGold.Add("host_" + strconv.Itoa(i+1))
	}
	if err := hlGold.Save(f.Name()); err != nil {
		t.Fatal(err)
	}
	if err := hlCheck.Load(f.Name()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(hlGold.Hosts, hlCheck.Hosts) {
		t.Errorf("Expected list: %s Got %s", hlGold, hlCheck)
	}
}
