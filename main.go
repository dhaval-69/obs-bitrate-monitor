package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"time"

	//"time"

	"github.com/gorilla/websocket"

	"obs_bitrate_monitor/Credential"
	"obs_bitrate_monitor/Structs"
)

var op0 Structs.Opcode_0
var op1 Structs.Opcode_1
var op6 Structs.Opcode_6
var op7 Structs.Opcode_7

var url string = "ws://127.0.0.1:4455"
var passwd string = Credential.OBS_PASSWORD

func main() {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("Connection Error: ", err)
	}
	mess := ReadMessage(conn)
	err = json.Unmarshal(mess, &op0)
	if err != nil {
		log.Fatal("Unmarshal Error: ", err)
	}
	AuthenticatingConnection(conn)
	mess = ReadMessage(conn)

	loop(conn)

}

func ReadMessage(conn *websocket.Conn) []byte {
	_, mess, err := conn.ReadMessage()
	if err != nil {
		log.Fatal("ReadMessage Error: ", err)
	}
	return mess
}
func calc_authentication() string {
	hash := sha256.New()
	hash.Write([]byte((passwd + op0.D.Authentication.Salt)))
	hash_encoded := hash.Sum(nil)
	base64_secret := base64.StdEncoding.EncodeToString(hash_encoded)
	hash_another := sha256.New()
	hash_another.Write([]byte(base64_secret + op0.D.Authentication.Challenge))
	authResponse := base64.StdEncoding.EncodeToString(hash_another.Sum(nil))
	return authResponse
}
func AuthenticatingConnection(conn *websocket.Conn) {
	authResponse := calc_authentication()

	op1.D.AuthMessage = authResponse
	op1.Op = 1
	op1.D.RpcVersion = op0.D.Rpc_version

	data, err := json.Marshal(op1)
	if err != nil {
		log.Fatal("Marshal Error: ", err)
	}
	err = conn.WriteMessage(websocket.TextMessage, data)
}
func SendRequest(conn *websocket.Conn, requestType string, requestId string) []byte {
	op6.Op = 6
	op6.D.RequestType = requestType
	op6.D.RequestID = requestId
	mess, err := json.Marshal(op6)
	if err != nil {
		log.Fatal("Marshal Error: ", err)
	}
	err = conn.WriteMessage(websocket.TextMessage, mess)
	if err != nil {
		log.Fatal("WriteMessage Error: ", err)
	}
	res := ReadMessage(conn)
	return res
}
func RecieveData(conn *websocket.Conn) Structs.Opcode_7 {
	res := SendRequest(conn, "GetStreamStatus", "request-1")
	err := json.Unmarshal(res, &op7)
	if err != nil {
		log.Println("Unmarshal Error: ", err)
	}
	return op7
}
func CalculateBitrate(previousByte int64, currentByte int64, elaspedTime float64) float64 {
	diff_bit := (currentByte - previousByte) * 8
	bitrate := float64(diff_bit) / (elaspedTime * 1000)
	return bitrate
}
func loop(conn *websocket.Conn) {
	data := RecieveData(conn)
	var bitrate float64
	previousByte := data.D.ResponseData.OutputBytes
	previousTime := time.Now()
	for {
		data = RecieveData(conn)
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
