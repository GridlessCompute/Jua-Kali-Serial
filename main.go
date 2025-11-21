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
	"strings"

	"github.com/tarm/serial"
)

const UNIX_SOCKET = "/tmp/bluecollar.sock"

const SERIAL_PORT = "/dev/ttyUSB0"
const BAUD_RATE = 9600

type SerialData struct {
	A0 float64
	A1 float64
	A2 float64
	A3 float64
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
	var SerialData SerialData

	fmt.Printf("Starting Serial Read on %s @ %d\n", SERIAL_PORT, BAUD_RATE)

	serialConf := &serial.Config{
		Name:        SERIAL_PORT,
		Baud:        BAUD_RATE,
		ReadTimeout: 1,
		Size:        8,
	}

	fmt.Println("at client creation")
	client := http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", UNIX_SOCKET)
			},
		},
	}

	fmt.Println("at stream creation")
	stream, err := serial.OpenPort(serialConf)
	if err != nil {
		fmt.Printf("Unable to open serial port %s: %v\n", SERIAL_PORT, err)
		return
	}

	fmt.Println("at for loop")
	for {
		scanner := bufio.NewScanner(stream)
		for scanner.Scan() {
			line := scanner.Text()
			valueList := strings.Split(line, ",")
			pairs := [][]string{}

			for _, pair := range valueList {
				pairs = append(pairs, strings.Split(pair, ":"))
			}

			for _, p := range pairs {
				if len(p) > 1 {
					val, err := strconv.ParseFloat(p[1], 32)
					if err != nil {
						fmt.Printf("Error converting value string to float %s: %v\n", p[1], err)
						return
					}

					switch p[0] {
					case "A0":
						SerialData.A0 = val
					case "A1":
						SerialData.A1 = val
					case "A2":
						SerialData.A2 = val
					case "A3":
						SerialData.A3 = val
					}
				}
			}

			fmt.Printf("Pin: %d Val: %f\n", 0, SerialData.A0)
			if err := sendSerialData(&client, "0", SerialData.A0); err != nil {
				fmt.Printf("Error sending data from A0: %v\n", err)
			}

			fmt.Printf("Pin: %d Val: %f\n", 1, SerialData.A1)
			if err := sendSerialData(&client, "1", SerialData.A1); err != nil {
				fmt.Printf("Error sending data from A1: %v\n", err)
			}

			fmt.Printf("Pin: %d Val: %f\n", 2, SerialData.A2)
			if err := sendSerialData(&client, "2", SerialData.A2); err != nil {
				fmt.Printf("Error sending data from A2: %v\n", err)
			}

			fmt.Printf("Pin: %d Val: %f\n", 3, SerialData.A3)
			if err := sendSerialData(&client, "3", SerialData.A3); err != nil {
				fmt.Printf("Error sending data from A3: %v\n", err)
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Error while scanning port %s: %v\n", SERIAL_PORT, err)
		}
	}
}
