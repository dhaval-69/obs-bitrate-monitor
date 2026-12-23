package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"github.com/gorilla/websocket"
	"obs_bitrate_monitor/Credential"
)

var url string = "ws://127.0.0.1:4455"
var passwd string =  Credential.OBS_PASSWORD

type Authentication struct {
	Challenge string `json:"challenge"`
	Salt      string `json:"salt"`
}
type D struct {
	Authentication Authentication `json:"authentication"`
	Obs_ws_version string         `json:"obsWebSocketVersoin"`
	Rpc_version    int            `json:"rpcVersion"`
}
type Json_struct struct {
	Op int `json:"op"`
	D  D   `json:"d"`
}

var json_data Json_struct

type D_client struct {
	RpcVersion  int    `json:"rpcVersion"`
	AuthMessage string `json:"authentication"`
}
type Json_struct_client struct {
	Op int      `json:"op"`
	D  D_client `json:"d"`
}

var json_data_for_sending Json_struct_client

func main() {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("Connection Error: ", err)
	}
	mess := ReadMessage(conn)
	err = json.Unmarshal(mess, &json_data)
	if err != nil {
		log.Fatal("Unmarshal Error: ", err)
	}
	authResponse := calc_authentication()


	json_data_for_sending.D.AuthMessage = authResponse
	json_data_for_sending.Op = 1
	json_data_for_sending.D.RpcVersion = json_data.D.Rpc_version

	data, err := json.Marshal(json_data_for_sending)
	if err != nil {
		log.Fatal("Marshal Error: ", err)
	}
	err = conn.WriteMessage(websocket.TextMessage, data)
	mess = ReadMessage(conn)
	fmt.Printf("%+v", string(mess))
	defer conn.Close()

}

func ReadMessage(conn *websocket.Conn) []byte{
	_, mess, err := conn.ReadMessage()
	if err != nil {
		log.Fatal("ReadMessage Error: ", err)
	}
	return mess
}
func calc_authentication() string {
	hash := sha256.New()
	hash.Write([]byte((passwd + json_data.D.Authentication.Salt)))
	hash_encoded := hash.Sum(nil)
	base64_secret := base64.StdEncoding.EncodeToString(hash_encoded)
	hash_another := sha256.New()
	hash_another.Write([]byte(base64_secret + json_data.D.Authentication.Challenge))
	authResponse := base64.StdEncoding.EncodeToString(hash_another.Sum(nil))
	return authResponse
}
