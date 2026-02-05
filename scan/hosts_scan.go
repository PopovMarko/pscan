package scan

import (
	"fmt"
	"net"
	"time"
)

type PortState struct {
	Port int
	Open state
}

type state bool

func (s state) String() string {
	if s {
		return "Open"
	}
	return "Closed"
}

type Results struct {
	Host      string
	NoFound   bool
	PortSates []PortState
}

func scanPort(host string, port int) PortState {
	p := PortState{
		Port: port,
		Open: false,
	}
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	connect, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return p
	}
	connect.Close()
	p.Open = true
	return p
}

func Run(hl *HostList, ports []int) []Results {
	res := make([]Results, 0, len(hl.Hosts))
	for _, h := range hl.Hosts {
		r := Results{
			Host: h,
		}
		if _, err := net.LookupHost(h); err != nil {
			r.NoFound = true
			res = append(res, r)
			continue
		}
		for _, p := range ports {
			r.PortSates = append(r.PortSates, scanPort(h, p))
		}
		res = append(res, r)
	}
	return res
}
