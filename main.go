package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/tarm/serial"
)

const UNIX_SOCKET = "/tmp/bluecollar.sock"
const SERIAL_PORT = "/dev/ttyUSB0"
const BAUD_RATE = 9600

type Config struct {
	UNIX_SOCKET string `json:"unix-socket"`
	SERIAL_PORT string `json:"serial-port"`
	BAUD_RATE   int    `json:"baud-rate"`
}

type SerialMsg struct {
	Device int     `json:"device"`
	Value  float64 `json:"value"`
}

type SerialMsgMaster struct {
	Msg []SerialMsg `json:"msg"`
}

func readConfig() (*Config, error) {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("error fetching config dir: %w", err)
	}

	file, err := os.Open(filepath.Join(confDir, "juakali", "serial.json"))
	if err != nil {
		return nil, fmt.Errorf("error opening config file: %w", err)
	}
	defer file.Close()

	var conf Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&conf); err != nil {
		return nil, fmt.Errorf("error decoding config: %w", err)
	}

	return &conf, nil
}

func makeConfigIfNeeded() error {
	basicConfig := Config{
		UNIX_SOCKET: "/tmp/bluecollar.sock",
		SERIAL_PORT: "/dev/ttyUSB0",
		BAUD_RATE:   9600,
	}

	conf, err := json.MarshalIndent(basicConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("error processing basic config: %w", err)
	}

	confDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("error fetching config dir: %w", err)
	}

	folderpath := filepath.Join(confDir, "juakali")
	confPath := filepath.Join(folderpath, "serial.json")

	_, err = os.Stat(folderpath)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(folderpath, 0755); err != nil {
			return fmt.Errorf("error creating config directory: %w", err)
		}
		fmt.Println("Created New Config Dir...")
	}

	_, err = os.Stat(confPath)
	if os.IsNotExist(err) {
		if err := os.WriteFile(confPath, conf, 0644); err != nil {
			return fmt.Errorf("error creating new basic config: %w", err)
		}
		fmt.Println("Created new basic config...")
	} else if err != nil {
		return fmt.Errorf("error checking config file: %w", err)
	} else {
		fmt.Println("Found Config File...")
	}

	return nil
}

func sendSerialData(client *http.Client, pin string, data float64) error {
	payload, err := json.Marshal(map[string]any{"id": pin, "message": data})
	if err != nil {
		return fmt.Errorf("error converting data to JSON: %w", err)
	}
	fmt.Println(string(payload))

	resp, err := client.Post("http://socket/serial", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("error sending POST request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code from server: %d", resp.StatusCode)
	}

	return nil
}

func main() {
	var (
		socket     string
		serialPort string
		baudRate   int
	)

	fmt.Println("Checking for config...")
	if err := makeConfigIfNeeded(); err != nil {
		fmt.Fprintf(os.Stderr, "There was an error checking/creating the config: %v\n", err)
	}

	conf, err := readConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "There was an error reading the config: %v\nFalling back to default values...\n", err)
		socket = UNIX_SOCKET
		serialPort = SERIAL_PORT
		baudRate = BAUD_RATE
	} else {
		socket = conf.UNIX_SOCKET
		serialPort = conf.SERIAL_PORT
		baudRate = conf.BAUD_RATE
	}

	fmt.Printf("Starting Serial Read on %s @ %d\n", serialPort, baudRate)

	serialConf := &serial.Config{
		Name: serialPort,
		Baud: baudRate,
		Size: 8,
	}

	client := http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", socket)
			},
		},
	}

	stream, err := serial.OpenPort(serialConf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to open serial port %s: %v\n", serialPort, err)
		os.Exit(1)
	}
	defer stream.Close()

	scanner := bufio.NewScanner(stream)
	for scanner.Scan() {
		var data SerialMsgMaster
		line := scanner.Text()

		if err := json.Unmarshal([]byte(line), &data); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing serial line: %v\n", err)
			continue
		}

		for _, dataPoint := range data.Msg {
			if err := sendSerialData(
				&client,
				strconv.Itoa(dataPoint.Device),
				math.Abs(dataPoint.Value),
			); err != nil {
				fmt.Fprintf(os.Stderr, "Error sending data from device %d: %v\n", dataPoint.Device, err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning port %s: %v\n", serialPort, err)
		os.Exit(1)
	}

	fmt.Println("Serial scanner exited cleanly.")
}
