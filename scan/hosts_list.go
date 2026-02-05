package scan

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
)

var ErrExists = errors.New("Host allready exists")
var ErrNoExists = errors.New("Host not found")

type HostList struct {
	Hosts []string
}

// Helper func for search host before ADD or REMOVE
func (hl *HostList) search(host string) (bool, int) {
	sort.Strings(hl.Hosts)
	i := sort.SearchStrings(hl.Hosts, host)
	if i < len(hl.Hosts) && hl.Hosts[i] == host {
		return true, i
	}
	return false, -1
}

// Func add's host to hosts list
func (hl *HostList) Add(host string) error {
	found, _ := hl.search(host)
	if found {
		return fmt.Errorf("%w, %s", ErrExists, host)
	}
	hl.Hosts = append(hl.Hosts, host)
	return nil
}

// Func removes host from hosts list
func (hl *HostList) Remove(host string) error {
	found, i := hl.search(host)
	if !found {
		return fmt.Errorf("%w, %s", ErrNoExists, host)
	}
	hl.Hosts = append(hl.Hosts[:i], hl.Hosts[i+1:]...)
	return nil
}

// Func loads hosts list from file
func (hl *HostList) Load(hostFile string) error {
	file, err := os.Open(hostFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		hl.Hosts = append(hl.Hosts, scanner.Text())
	}
	return nil
}

// Func saves hosts to file
func (hl *HostList) Save(hostFile string) error {
	out := ""
	for _, host := range hl.Hosts {
		out += fmt.Sprintln(host)
	}
	if err := os.WriteFile(hostFile, []byte(out), 0644); err != nil {
		return err
	}
	return nil
}
