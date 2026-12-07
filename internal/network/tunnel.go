package network

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"time"
)

const tunnelTimeout = 15 * time.Second

// hostName matches what may appear in a domain name.
var hostName = regexp.MustCompile(`^[a-z0-9.-]+$`)

// StartTunnel asks localhost.run for a public address that forwards to
// localAddress. It runs the system's ssh command, and needs no account. Call
// stop to close the tunnel.
func StartTunnel(localAddress string) (publicAddress string, stop func(), err error) {
	cmd := exec.Command("ssh",
		"-T",                  // no terminal
		"-o", "BatchMode=yes", // never stop to ask for a password
		"-o", "ConnectTimeout=10",
		"-o", "StrictHostKeyChecking=accept-new", // trust the server on first use
		"-o", "ServerAliveInterval=30", // notice a dead connection
		"-o", "ExitOnForwardFailure=yes",
		"-R", "80:"+localAddress, // forward their port 80 to us
		"nokey@localhost.run",
		"--", "--output", "json", // an option for localhost.run
	)

	output, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, err // for example, ssh is not installed
	}
	stop = func() {
		cmd.Process.Kill()
		cmd.Wait()
	}

	// Killing ssh ends the reading below, so it cannot wait forever.
	timer := time.AfterFunc(tunnelTimeout, func() { cmd.Process.Kill() })
	defer timer.Stop()

	reader := bufio.NewReader(output)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			stop()
			return "", nil, errors.New("localhost.run gave no address")
		}

		// Most lines are a welcome text. One is a JSON event with the address.
		var event struct{ Type, Subject string }
		if json.Unmarshal(line, &event) == nil &&
			event.Type == "run.localhost.tunnel.registered" &&
			hostName.MatchString(event.Subject) {
			// Keep reading, or ssh would stall once its output fills up.
			go io.Copy(io.Discard, reader)
			return event.Subject, stop, nil
		}
	}
}
