package Structs

type Authentication struct {
	Challenge string `json:"challenge"`
	Salt      string `json:"salt"`
}
type D struct {
	Authentication Authentication `json:"authentication"`
	Obs_ws_version string         `json:"obsWebSocketVersoin"`
	Rpc_version    int            `json:"rpcVersion"`
}
type Opcode_0 struct {
	Op int `json:"op"`
	D  D   `json:"d"`
}

type D_op1 struct {
	RpcVersion  int    `json:"rpcVersion"`
	AuthMessage string `json:"authentication"`
}
type Opcode_1 struct {
	Op int   `json:"op"`
	D  D_op1 `json:"d"`
}

type D_op6 struct {
	RequestType string `json:"requestType"`
	RequestID   string `json:"requestId"`
}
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
type Opcode_7 struct {
	Op int   `json:"op"`
	D  D_op7 `json:"d"`
}
