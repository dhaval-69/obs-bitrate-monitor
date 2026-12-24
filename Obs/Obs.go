package Obs

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"obs_bitrate_monitor/Opcodes"

	"github.com/gorilla/websocket"
)

// Returns initial json data from obs for authentication (opcode 0)
func ConnectingToObs(conn *websocket.Conn) (Opcodes.Opcode_0, error) {
	var temp Opcodes.Opcode_0
	_, mess, err := conn.ReadMessage()
	if err != nil {
		return temp, err
	}
	err = json.Unmarshal(mess, &temp)
	if err != nil {
		return temp, err
	}
	return temp, err
}

// Returns idenfied message from obs. Calculates authentication key and sends it to obs for authentication
func AuthenticatingConnection(conn *websocket.Conn, op0 Opcodes.Opcode_0, passwd string) ([]byte, error) {
	var op1 Opcodes.Opcode_1

	hash := sha256.New()
	hash.Write([]byte((passwd + op0.D.Authentication.Salt)))
	hash_encoded := hash.Sum(nil)
	base64_secret := base64.StdEncoding.EncodeToString(hash_encoded)
	hash_another := sha256.New()
	hash_another.Write([]byte(base64_secret + op0.D.Authentication.Challenge))
	authentication := base64.StdEncoding.EncodeToString(hash_another.Sum(nil))

	op1.D.AuthMessage = authentication
	op1.Op = 1
	op1.D.RpcVersion = op0.D.Rpc_version

	data, err := json.Marshal(op1)
	if err != nil {
		return data, err
	}
	err = conn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		return data, err
	}
	return data, err
}

// Returns sent message bytes. Sends Request to obs (opcode 6)
func SendRequest(conn *websocket.Conn, requestType string, requestId string) ([]byte, error) {
	var op6 Opcodes.Opcode_6
	op6.Op = 6
	op6.D.RequestType = requestType
	op6.D.RequestID = requestId
	mess, err := json.Marshal(op6)
	if err != nil {
		return mess, err
	}
	err = conn.WriteMessage(websocket.TextMessage, mess)
	if err != nil {
		return mess, err
	}
	return mess, err
}

// Returns Data json format. Receives Data from obs after sending (opcode 6) request (Only retrieves opcode 7 data)
func ReceiveData(conn *websocket.Conn) (Opcodes.Opcode_7, error) {
	var op7 Opcodes.Opcode_7
	var op Opcodes.Opcode
	_, err := SendRequest(conn, "GetStreamStatus", "request-1")
	if err != nil {
		return op7, err
	}
	_, data, err := conn.ReadMessage()
	if err != nil {
		return op7, err
	}
	err = json.Unmarshal(data, &op)
	if op.Op != 7 || err != nil{
		return op7, err
	}
	err = json.Unmarshal(data, &op7)
	if err != nil {
		return op7, err
	}
	return op7, err
}
