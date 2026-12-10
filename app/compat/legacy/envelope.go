package legacy

// Envelope 描述旧版统一响应信封（utils.JsonResponse 输出的 code/msg/data，键按字母序）。
// 仅用于 Swagger 文档：成功时 code=1、msg="OK"；业务错误时 HTTP 状态仍为 200，code 为错误码、data 为 null。
type Envelope struct {
	Code int    `json:"code" example:"1"`                                  // 业务状态码：1 表示成功，其余见错误码表
	Msg  string `json:"msg" example:"OK"`                                  // 提示信息
	Data any    `json:"data" swaggertype:"object" extensions:"x-nullable"` // 业务数据；错误时为 null
}
