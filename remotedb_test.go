// Copyright (c) 2026 ABUZUCOM LLC
// SPDX-License-Identifier: BSD-3-Clause

package prolink

import (
	"net"
	"sync"
	"testing"
	"time"
)

const testDeviceID DeviceID = 0x02

// newLinkedRemoteDB returns a RemoteDB with one linked device. The returned
// net.Conn is the player side of that connection.
func newLinkedRemoteDB() (*RemoteDB, *Device, net.Conn) {
	client, player := net.Pipe()
	device := &Device{ID: testDeviceID, Type: DeviceTypeCDJ}

	rd := newRemoteDB()
	rd.conns[testDeviceID] = &deviceConnection{
		remoteDB:   rd,
		device:     device,
		lock:       &sync.Mutex{},
		conn:       client,
		timeout:    time.Second,
		disconnect: make(chan bool, 1),
	}

	return rd, device, player
}

// answerWithEmptyMenu replies to one menu query without any menu items.
func answerWithEmptyMenu(player net.Conn) error {
	if _, err := readMessagePacket(player); err != nil {
		return err
	}

	available := &genericPacket{
		messageType: msgTypeResponse,
		arguments:   []field{fieldNumber04(msgTypeGetMetadata), fieldNumber04(0)},
	}
	if _, err := player.Write(available.bytes()); err != nil {
		return err
	}

	if _, err := readMessagePacket(player); err != nil {
		return err
	}

	for _, messageType := range []uint16{msgTypeMenuHeader, msgTypeMenuFooter} {
		packet := &genericPacket{messageType: messageType}
		if _, err := player.Write(packet.bytes()); err != nil {
			return err
		}
	}

	return nil
}

func TestGetTrackRejectsReplyWithoutTitle(t *testing.T) {
	rd, _, player := newLinkedRemoteDB()
	defer player.Close()

	answered := make(chan error, 1)
	go func() { answered <- answerWithEmptyMenu(player) }()

	track, err := rd.GetTrack(&TrackKey{TrackID: 1, DeviceID: testDeviceID})
	if err == nil {
		t.Fatalf("expected a reply without a title to be rejected, got %v", track)
	}
	if err := <-answered; err != nil {
		t.Fatalf("simulated player failed: %s", err)
	}
}

func TestClosedDeviceConnectionReturnsErrors(t *testing.T) {
	rd, _, player := newLinkedRemoteDB()
	defer player.Close()

	conn := rd.conns[testDeviceID]
	conn.Close()
	conn.Close()

	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Fatal("expected a read on a closed connection to fail")
	}
	if _, err := conn.Write([]byte{0}); err == nil {
		t.Fatal("expected a write on a closed connection to fail")
	}
}

// The race detector reports unguarded access to the link state here.
func TestIsLinkedDuringDisconnect(t *testing.T) {
	rd, device, player := newLinkedRemoteDB()
	defer player.Close()

	if !rd.IsLinked(testDeviceID) {
		t.Fatal("expected the device to start linked")
	}

	closed := make(chan struct{})
	go func() {
		rd.closeConnection(device)
		close(closed)
	}()

	for deadline := time.Now().Add(time.Second); rd.IsLinked(testDeviceID); {
		if time.Now().After(deadline) {
			t.Fatal("expected the device to become unlinked")
		}
	}
	<-closed
}
