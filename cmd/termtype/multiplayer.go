package main

import (
	"strings"

	"github.com/mdmarufbinsalim/termtype/internal/network"
	"github.com/mdmarufbinsalim/termtype/internal/texts"
	"github.com/mdmarufbinsalim/termtype/internal/ui"
)

const maxCodeLength = 60

// runMultiplayer asks whether to host or join, then enters the session.
func runMultiplayer(keys <-chan byte) {
	choice, ok := chooseOption(keys, "MULTIPLAYER", []string{"CREATE SESSION", "JOIN SESSION"})
	if !ok {
		return
	}

	if choice == 0 {
		createSession(keys)
		return
	}

	input, ok := readCode(keys)
	if !ok {
		return
	}
	address, err := network.Decode(input)
	if err != nil {
		showErrorAndWait(keys, "COULD NOT JOIN: "+err.Error())
		return
	}
	joinSession(keys, address, nil, "")
}

// createSession hosts a session and joins it like any other player.
func createSession(keys <-chan byte) {
	text, err := texts.Random()
	if err != nil {
		showErrorAndWait(keys, "COULD NOT LOAD A TEXT: "+err.Error())
		return
	}
	server, err := network.StartServer(text)
	if err != nil {
		showErrorAndWait(keys, "COULD NOT CREATE A SESSION: "+err.Error())
		return
	}
	defer server.Close()

	ui.ShowStatus("GETTING A PUBLIC ADDRESS...")
	public, stop, err := network.StartTunnel(server.LocalAddress())
	if err != nil {
		showErrorAndWait(keys, "COULD NOT GET A PUBLIC ADDRESS: "+err.Error()+
			". Check your internet connection and that ssh is installed.")
		return
	}
	defer stop()

	// The host talks to its own server directly, without the tunnel.
	joinSession(keys, "http://"+server.LocalAddress(), server, network.Encode(public))
}

// joinSession connects and stays in the session until the player leaves. server
// is nil and code is empty unless this player is the host.
func joinSession(keys <-chan byte, address string, server *network.Server, code string) {
	ui.ShowStatus("CONNECTING...")

	client, err := network.Join(address)
	if err != nil {
		showErrorAndWait(keys, "COULD NOT JOIN: "+err.Error())
		return
	}
	defer client.Leave()

	r := race{client: client, server: server, code: code}
	r.run(keys)
}

// readCode lets the user type or paste a join code. It returns false if the
// user quits.
func readCode(keys <-chan byte) (string, bool) {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ234567-"

	code := ""
	ui.ShowJoin(code)

	for key := range keys {
		switch {
		case key == keyCtrlC:
			return "", false
		case key == keyEnter && code != "":
			return code, true
		case key == keyBackspace && code != "":
			code = code[:len(code)-1]
		case strings.IndexByte(allowed, key) >= 0 && len(code) < maxCodeLength:
			code += string(rune(key))
		}
		ui.ShowJoin(code)
	}
	return "", false
}

func showErrorAndWait(keys <-chan byte, message string) {
	ui.ShowError(message)
	waitForExit(keys)
}
