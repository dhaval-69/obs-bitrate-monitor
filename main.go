package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gorilla/websocket"

	"obs_bitrate_monitor/Credential"
	"obs_bitrate_monitor/Obs"
	"obs_bitrate_monitor/Opcodes"
)

func main() {
	url := "ws://127.0.0.1:4455"
	passwd := Credential.OBS_PASSWORD
	var op2 Opcodes.Opcode_2

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Println("Error: ", err)
		os.Exit(1)
	}

	op0, err := Obs.ConnectingToObs(conn)
	if err != nil {
		log.Println("Error: ", err)
	}
	mess, err := Obs.AuthenticatingConnection(conn, op0, passwd)
	if err != nil {
		log.Println("Error: ", err)
	}

	_, mess, err = conn.ReadMessage()
	err = json.Unmarshal(mess, &op2)
	if err != nil {
		log.Println("Error: ", err)
	}
	loop(conn)

}

func loop(conn *websocket.Conn) {
	data, err := Obs.ReceiveData(conn)
	if err != nil {
		log.Println("Error: ", err)
	}

	var bitrate float64
	previousByte := data.D.ResponseData.OutputBytes
	previousTime := time.Now()
	for {
		data, err = Obs.ReceiveData(conn)
		if err != nil {
			log.Println("Error: ", err)
		}
		currentByte := data.D.ResponseData.OutputBytes
		currentTime := time.Now()
		elaspedTime := currentTime.Sub(previousTime).Seconds()
		if elaspedTime > 0 && currentByte > previousByte {
			bitrate = CalculateBitrate(previousByte, currentByte, elaspedTime)
		} else if currentByte < previousByte {
			bitrate = 0
		}

		fmt.Printf("%.0f kbps | Current Byte: %v | Previous Byte: %v\n", bitrate, currentByte, previousByte)
		previousByte = currentByte
		previousTime = currentTime
		time.Sleep(time.Second)
	}
}
func CalculateBitrate(previousByte int64, currentByte int64, elapsedTime float64) float64 {
	diff_bit := (currentByte - previousByte) * 8
	return (float64(diff_bit) / (elapsedTime * 1000))
}
