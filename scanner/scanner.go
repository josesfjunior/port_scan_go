package scanner

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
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
			totalPorts++
		}
	}

	fmt.Fprintf(os.Stderr, "Starting scan: %d host(s), %d port(s) total, concurrency=%d\n", totalHosts, totalPorts, concurrency)

	results := make(chan models.HostStatus, totalHosts)
	var finishedHosts int32
	var totalOpenPorts int32

	sem := make(chan struct{}, concurrency)

	var wgHosts sync.WaitGroup
	wgHosts.Add(totalHosts)

	for _, h := range hosts.List {
		h := h
		go func() {
			defer wgHosts.Done()

			var ports []models.Port
			if h.PortList != nil {
				ports = append(ports, h.PortList.List...)
			}
			if h.Port != nil {
				ports = append(ports, *h.Port)
			}

			fmt.Fprintf(os.Stderr, "Scanning host %s (%d port(s))...\n", h.Target, len(ports))

			resultsByIdx := make([]models.PortStatus, len(ports))
			var wgPorts sync.WaitGroup
			wgPorts.Add(len(ports))

			for idx, p := range ports {
				idx := idx
				p := p

				go func() {
					defer wgPorts.Done()
					sem <- struct{}{}
					defer func() { <-sem }()

					dialCtx, cancel := context.WithTimeout(context.Background(), timeout)
					defer cancel()

					open, err := TryConnect(dialCtx, h.Target, p.Number, timeout)

					ps := models.PortStatus{
						Type:   p.Type,
						Number: p.Number,
						Open:   open,
					}
					if err != nil && !open {
						ps.Error = err.Error()
					}
					resultsByIdx[idx] = ps
				}()
			}

			wgPorts.Wait()

			openCount := 0
			for _, ps := range resultsByIdx {
				if ps.Open {
					openCount++
				}
			}
			atomic.AddInt32(&totalOpenPorts, int32(openCount))
			idxDone := atomic.AddInt32(&finishedHosts, 1)

			fmt.Fprintf(os.Stderr, "Done %s: checked %d port(s), %d open. Progress: %d/%d hosts completed\n",
				h.Target, len(ports), openCount, idxDone, totalHosts)

			results <- models.HostStatus{
				Target: h.Target,
				Ports:  resultsByIdx,
			}
		}()
	}

	go func() {
		wgHosts.Wait()
		close(results)
	}()

	collected := make([]models.HostStatus, totalHosts)
	for hostStatus := range results {
		for i, h := range hosts.List {
			if h.Target == hostStatus.Target {
				collected[i] = hostStatus
				break
			}
		}
	}

	out.List = collected

	elapsed := time.Since(start)
	fmt.Fprintf(os.Stderr, "Scan complete: %d host(s), %d port(s) scanned, %d open, elapsed=%s\n",
		totalHosts, totalPorts, atomic.LoadInt32(&totalOpenPorts), elapsed.Round(time.Millisecond))

	return out
}
