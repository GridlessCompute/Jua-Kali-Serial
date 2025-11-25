package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/tarm/serial"
)

const UNIX_SOCKET = "/tmp/bluecollar.sock"

const SERIAL_PORT = "/dev/ttyUSB0"
const BAUD_RATE = 9600

type SerialMsg struct {
	Device int     `json:"device"`
	Value  float64 `json:"value"`
}

func sendSerialData(client *http.Client, pin string, data float64) error {
	json, err := json.Marshal(map[string]any{"id": pin, "message": data})
	fmt.Println((string(json)))
	if err != nil {
		return fmt.Errorf("error while converting data to json: %w", err)
	}

	resp, err := client.Post("http://socket/serial", "application/json", bytes.NewBuffer(json))
	if err != nil {
		return fmt.Errorf("error while sending POST request: %w", err)
	}
	resp.Body.Close()
	return nil
}

func main() {
	fmt.Printf("Starting Serial Read on %s @ %d\n", SERIAL_PORT, BAUD_RATE)

	serialConf := &serial.Config{
		Name:        SERIAL_PORT,
		Baud:        BAUD_RATE,
		ReadTimeout: 1,
		Size:        8,
	}

	client := http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", UNIX_SOCKET)
			},
		},
	}

	stream, err := serial.OpenPort(serialConf)
	if err != nil {
		fmt.Printf("Unable to open serial port %s: %v\n", SERIAL_PORT, err)
		return
	}

	for {
		scanner := bufio.NewScanner(stream)
		for scanner.Scan() {
			var data []SerialMsg
			line := scanner.Text()

			if err := json.Unmarshal([]byte(line), &data); err != nil {
				fmt.Printf("Error while Parsing serial line: %v\n", err)
			}

			for _, dataPoint := range data {
				if err := sendSerialData(
					&client,
					strconv.Itoa(dataPoint.Device),
					dataPoint.Value,
				); err != nil {
					fmt.Printf("Error sending data from A0: %v\n", err)
				}
			}

			if err := scanner.Err(); err != nil {
				fmt.Printf("Error while scanning port %s: %v\n", SERIAL_PORT, err)
			}
		}
	}
}
