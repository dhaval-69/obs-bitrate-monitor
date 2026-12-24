package Opcodes

type Opcode struct{
	Op int `json:"op"`
}

type Authentication struct {
	Challenge string `json:"challenge"`
	Salt      string `json:"salt"`
}
type D struct {
	Authentication Authentication `json:"authentication"`
	Obs_ws_version string         `json:"obsWebSocketVersoin"`
	Rpc_version    int            `json:"rpcVersion"`
}
// Initial Data Struture OBS sends with data for authentication
type Opcode_0 struct {
	Op int `json:"op"`
	D  D   `json:"d"`
}

type D_op1 struct {
	RpcVersion  int    `json:"rpcVersion"`
	AuthMessage string `json:"authentication"`
}
// Data Sent to obs with auth key for identification
type Opcode_1 struct {
	Op int   `json:"op"`
	D  D_op1 `json:"d"`
}

type D_op2 struct {
	NegotiatedRpcVersion  int    `json:"negotiatedRpcVersion"`
}
// Identified message from obs
type Opcode_2 struct {
	Op int   `json:"op"`
	D  D_op2 `json:"d"`
}

//type D_op5 struct {
//	EventType string `json:"eventType"`
//	EventIntent int `json:"eventIntent"`
//	EventData any `json:"eventData"`
//}
//type Opcode_5 struct {
//	Op int `json:"op"`
//	D D_op5 `json:"d"`
//}

type D_op6 struct {
	RequestType string `json:"requestType"`
	RequestID   string `json:"requestId"`
}
// Request Type and ID data sent to obs
type Opcode_6 struct {
	Op int   `json:"op"`
	D  D_op6 `json:"d"`
}
type responseData struct {
	OutputActive        bool    `json:"outputActive"`
	OutputBytes         int64   `json:"outputBytes"`
	OutputCongestion    float64 `json:"outputCongestion"`
	OutputDuration      int64   `json:"outputDuration"`
	OutputReconnecting  bool    `json:"outputReconnecting"`
	OutputSkippedFrames int64   `json:"outputSkippedFrames"`
	OutputTimecode      string  `json:"outputTimecode"`
	OutputTotalFrames   int64   `json:"outputTotalFrames"`
}
type requestStatus struct {
	Code   int  `json:"code"`
	Result bool `json:"result"`
}
type D_op7 struct {
	RequestType   string        `json:"requestType"`
	RequestID     string        `json:"requestId"`
	RequestStatus requestStatus `json:"requestStatus"`
	ResponseData  responseData  `json:"responseData"`
}
// Response data from obs according to request made in Opcode6
type Opcode_7 struct {
	Op int   `json:"op"`
	D  D_op7 `json:"d"`
}
