package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"testing"

	"pragprog.com/rggo/cobra/pscan/scan"
)

var hosts = []string{
	"Host_1",
	"Host_2",
	"Host_3",
}

func TestHostActions(t *testing.T) {
	var testCases = []struct {
		name       string
		args       []string
		expectOut  string
		initList   bool
		actionFunc func(io.Writer, string, []string) error
	}{
		{name: "Action add",
			args:       hosts,
			expectOut:  "Host Host_1 added to list\nHost Host_2 added to list\nHost Host_3 added to list\n",
			initList:   false,
			actionFunc: addAction,
		},
		{name: "Action delete",
			args:       hosts,
			expectOut:  "Host Host_1 deleted from list\nHost Host_2 deleted from list\nHost Host_3 deleted from list\n",
			initList:   true,
			actionFunc: deleteAction,
		},
		{name: "Action list",
			args:       []string{},
			expectOut:  "Host_1\nHost_2\nHost_3\n",
			initList:   true,
			actionFunc: listAction,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tfile, cleanup := setup(t, hosts, tc.initList)
			defer cleanup()
			var buffer = &bytes.Buffer{}
			if err := tc.actionFunc(buffer, tfile, tc.args); err != nil {
				t.Fatal(err)
			}
			if buffer.String() != tc.expectOut {
				t.Errorf("Expected: %s, Got %s", tc.expectOut, buffer.String())
			}
		})
	}
}

func setup(t *testing.T, hosts []string, initList bool) (string, func()) {
	hl := &scan.HostList{}
	f, err := os.CreateTemp(".", "scan")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if initList {
		for _, h := range hosts {
			if err := hl.Add(h); err != nil {
				t.Fatal(err)
			}
		}
	}
	hl.Save(f.Name())
	return f.Name(), func() {
		os.Remove(f.Name())
	}
}

func TestScanAction(t *testing.T) {
	hosts := []string{
		"localhost",
		"NoFoundHost",
	}
	ports := []int{}

	tFile, cleanUp := setup(t, hosts, true)
	defer cleanUp()

	ln, err := net.Listen("tcp", net.JoinHostPort("localhost", "0"))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatal(err)
	}
	ports = append(ports, port)

	expRes := fmt.Sprintf("localhost\nPort: %d is Open\n\nNoFoundHost  host not found\n\n", ports[0])
	var buffer bytes.Buffer
	if err := scanAction(&buffer, tFile, ports); err != nil {
		t.Fatalf("No errors expected %s", err)
	}
	if buffer.String() != expRes {
		t.Errorf("Expected out:\n%s got:\n", buffer.String())
	}
}
