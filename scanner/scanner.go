package scanner

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/josesfjunior/port_scan/models"
)

func TryConnect(ctx context.Context, target string, port int, timeout time.Duration) (bool, error) {
	d := net.Dialer{Timeout: timeout}
	address := net.JoinHostPort(target, strconv.Itoa(port))
	conn, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return false, err
	}
	_ = conn.Close()
	return true, nil
}

func ScanHost(ctx context.Context, h models.Host, timeout time.Duration) models.HostStatus {
	res := models.HostStatus{Target: h.Target}
	var ports []models.Port
	if h.PortList != nil {
		ports = append(ports, h.PortList.List...)
	}
	if h.Port != nil {
		ports = append(ports, *h.Port)
	}

	for _, p := range ports {
		open, err := TryConnect(ctx, h.Target, p.Number, timeout)
		ps := models.PortStatus{
			Type:   p.Type,
			Number: p.Number,
			Open:   open,
		}
		if err != nil && !open {
			ps.Error = err.Error()
		}
		res.Ports = append(res.Ports, ps)
	}
	return res
}

func ScanHostsParallel(ctx context.Context, hosts models.Hosts, timeout time.Duration, concurrency int) models.HostsStatus {
	start := time.Now()
	out := models.HostsStatus{}
	if concurrency < 1 {
		concurrency = 1
	}

	totalHosts := len(hosts.List)
	var totalPorts int32
	for _, h := range hosts.List {
		if h.PortList != nil {
			totalPorts += int32(len(h.PortList.List))
		}
		if h.Port != nil {
			totalPorts += 1
		}
	}

	fmt.Fprintf(os.Stderr, "Starting scan: %d host(s), %d port(s) total, concurrency=%d\n", totalHosts, totalPorts, concurrency)

	sem := make(chan struct{}, concurrency)
	type resultItem struct {
		index int
		h     models.HostStatus
	}
	results := make(chan resultItem)

	var finishedHosts int32
	var totalOpenPorts int32

	for i, h := range hosts.List {
		i := i
		h := h
		go func() {
			var ports []models.Port
			if h.PortList != nil {
				ports = append(ports, h.PortList.List...)
			}
			if h.Port != nil {
				ports = append(ports, *h.Port)
			}

			fmt.Fprintf(os.Stderr, "Scanning host %s (%d port(s))...\n", h.Target, len(ports))

			type psres struct {
				idx int
				ps  models.PortStatus
			}
			ch := make(chan psres, len(ports))

			for idx, p := range ports {
				idx := idx
				p := p
				sem <- struct{}{}
				go func() {
					defer func() { <-sem }()
					open, err := TryConnect(ctx, h.Target, p.Number, timeout)
					ps := models.PortStatus{
						Type:   p.Type,
						Number: p.Number,
						Open:   open,
					}
					if err != nil && !open {
						ps.Error = err.Error()
					}
					ch <- psres{idx: idx, ps: ps}
				}()
			}

			resultsByIdx := make([]models.PortStatus, len(ports))
			openCount := 0
			for k := 0; k < len(ports); k++ {
				r := <-ch
				resultsByIdx[r.idx] = r.ps
				if resultsByIdx[r.idx].Open {
					openCount++
				}
			}
			close(ch)

			atomic.AddInt32(&totalOpenPorts, int32(openCount))
			idxDone := atomic.AddInt32(&finishedHosts, 1)

			fmt.Fprintf(os.Stderr, "Done %s: checked %d port(s), %d open. Progress: %d/%d hosts completed\n",
				h.Target, len(ports), openCount, idxDone, totalHosts)

			hostStatus := models.HostStatus{
				Target: h.Target,
				Ports:  resultsByIdx,
			}
			results <- resultItem{index: i, h: hostStatus}
		}()
	}

	collected := make([]models.HostStatus, totalHosts)
	for i := 0; i < totalHosts; i++ {
		r := <-results
		collected[r.index] = r.h
	}
	close(results)

	out.List = collected

	elapsed := time.Since(start)
	fmt.Fprintf(os.Stderr, "Scan complete: %d host(s), %d port(s) scanned, %d open, elapsed=%s\n",
		totalHosts, totalPorts, atomic.LoadInt32(&totalOpenPorts), elapsed.Round(time.Millisecond))

	return out
}
