package response

type BaseResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	Result string `json:"result"`
}
