package scan_test

import (
	"net"
	"strconv"
	"testing"

	"pragprog.com/rggo/cobra/pscan/scan"
)

func TestStateString(t *testing.T) {
	s := scan.PortState{}
	if s.Open.String() != "Closed" {
		t.Errorf("Return should be Closed, got %s", s.Open.String())
	}
	s.Open = true
	if s.Open.String() != "Open" {
		t.Errorf("peturn should be Open, got %s", s.Open.String())
	}
}

func TestRunHostFound(t *testing.T) {
	testCases := []struct {
		name        string
		expectState string
	}{
		{name: "Open port",
			expectState: "Open"},
		{name: "Closed port",
			expectState: "Closed"},
	}

	host := "localhost"
	hl := &scan.HostList{}
	hl.Add(host)

	ports := []int{}

	listeners := []net.Listener{}

	for _, tc := range testCases {

		ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			t.Fatal(err)
		}

		listeners = append(listeners, ln)

		_, portStr, err := net.SplitHostPort(ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}

		port, err := strconv.Atoi(portStr)
		if err != nil {
			t.Fatal(err)
		}
		ports = append(ports, port)
		if tc.name == "Closed port" {
			ln.Close()
		}
	}
	defer cleanUp(listeners)

	res := scan.Run(hl, ports)

	if len(res) != 1 {
		t.Errorf("Should be 1 host, got %d", len(res))
	}
	if res[0].Host != host {
		t.Errorf("Host should be localhost, got %s", res[0].Host)
	}
	if res[0].NoFound {
		t.Errorf("locathost should be Found, got %t", res[0].NoFound)
	}
	if len(res[0].PortSates) != 2 {
		t.Errorf("Should be 2 ports, got %d", len(res[0].PortSates))
	}
	for i, tc := range testCases {
		t.Logf("Port No: %d", ports[i])
		if res[0].PortSates[i].Port != ports[i] {
			t.Errorf("Expect port No ports[i], got %d", res[0].PortSates[i].Port)
		}
		if res[0].PortSates[i].Open.String() != tc.expectState {
			t.Errorf("Expect port No: %d as %s, got %s", ports[i], tc.expectState, res[0].PortSates[i].Open.String())
		}
	}
}

func cleanUp(listeners []net.Listener) {
	for _, ln := range listeners {
		ln.Close()
	}
}

func TestRunHostNotFound(t *testing.T) {
	host := "398.398.398.398"
	hl := &scan.HostList{}
	hl.Add(host)
	res := scan.Run(hl, []int{})
	if len(res) != 1 {
		t.Errorf("Should be 1 result, got %d", len(res))
	}
	if !res[0].NoFound {
		t.Errorf("Field NoFound should be true, got %t", res[0].NoFound)
	}
}
