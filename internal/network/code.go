package network

import (
	"encoding/base32"
	"encoding/hex"
	"errors"
	"strings"
)

// A join code is a shorter way to write a localhost.run address. It is NOT
// encryption: anyone can turn a code back into the address.
//
// The first letter says what follows:
//
//	P  <hex>.app.lhr.life: only the hex part is stored
//	H  any other lhr.life name, stored in full
const (
	shortSuffix  = ".app.lhr.life" // the usual form of a public address
	publicSuffix = ".lhr.life"     // every public address ends like this
)

// encoding uses only A-Z and 2-7, so there is no 0/O or 1/I to confuse.
var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Encode turns a public address into a join code such as PXEU-4Y37-WC2C-Q.
func Encode(address string) string {
	if label, found := strings.CutSuffix(address, shortSuffix); found {
		if data, err := hex.DecodeString(label); err == nil && hex.EncodeToString(data) == label {
			return group("P" + encoding.EncodeToString(data))
		}
	}
	return group("H" + encoding.EncodeToString([]byte(address)))
}

// Decode turns a join code back into an address. A code can only ever lead to
// a localhost.run address.
func Decode(input string) (string, error) {
	invalid := errors.New("that code is not valid")

	code := strings.ToUpper(strings.ReplaceAll(input, "-", ""))
	if len(code) < 2 {
		return "", invalid
	}
	data, err := encoding.DecodeString(code[1:])
	if err != nil {
		return "", invalid
	}

	switch code[0] {
	case 'P':
		return hex.EncodeToString(data) + shortSuffix, nil
	case 'H':
		if address := string(data); hostName.MatchString(address) && strings.HasSuffix(address, publicSuffix) {
			return address, nil
		}
	}
	return "", invalid
}

// group adds a dash after every four characters, to make a code easy to read.
func group(code string) string {
	var parts []string
	for len(code) > 4 {
		parts = append(parts, code[:4])
		code = code[4:]
	}
	return strings.Join(append(parts, code), "-")
}
