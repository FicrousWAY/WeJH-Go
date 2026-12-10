package legacy

// 本文件中的类型只用于 Swagger 文档：字段与线上实际返回的 JSON 一致（由 swaggercheck 用真实响应校验），
// 代码运行时仍直接输出上游解析结果。

// RawEnvelope 是 data 原样透传上游（funnel）结果的信封：data 的结构由上游决定，可能是对象、数组或 null。
type RawEnvelope struct {
	Code int    `json:"code" example:"1"`
	Msg  string `json:"msg" example:"OK"`
	Data any    `json:"data" extensions:"x-nullable"`
}

// busTimeDTO 是校车班次。
type busTimeDTO struct {
	DepartureTime string `json:"departure_time"`
	OrderedSeats  int    `json:"ordered_seats"`
	RemainSeats   int    `json:"remain_seats"`
}

// busLineDTO 是一条校车线路。
type busLineDTO struct {
	BusTime  []busTimeDTO `json:"bus_time"`
	Name     string       `json:"name"`
	Price    int          `json:"price"`
	Stations []string     `json:"stations"`
}

// busInfoDTO 是校车信息（易校园 BusInfoResp）。
type busInfoDTO struct {
	List      []busLineDTO `json:"list"`
	UpdatedAt string       `json:"updated_at"`
}

// busAnnouncementItemDTO 是一条校车公告。
type busAnnouncementItemDTO struct {
	Abstract    string   `json:"abstract"`
	Author      string   `json:"author"`
	Content     []string `json:"content"`
	PublishedAt string   `json:"published_at"`
	Title       string   `json:"title"`
}

// busAnnouncementDTO 是校车公告分页结果（易校园 BusAnnouncementResp）。
type busAnnouncementDTO struct {
	List      []busAnnouncementItemDTO `json:"list"`
	Total     int                      `json:"total"`
	UpdatedAt string                   `json:"updated_at"`
}

// cardRecordDTO 是一条校园卡消费记录。
type cardRecordDTO struct {
	Address string `json:"address"`
	Money   string `json:"money"`
	Time    string `json:"time"`
}

// elecBalanceDTO 是电费余额。
type elecBalanceDTO struct {
	DisplayRoomName string  `json:"display_room_name"`
	RoomStrConcat   string  `json:"room_str_concat"`
	Soc             float64 `json:"soc"`
}

// elecRechargeDTO 是一条电费充值记录。
type elecRechargeDTO struct {
	Datetime string `json:"datetime"`
	Money    string `json:"money"`
}

// elecUsageDTO 是一条用电记录。
type elecUsageDTO struct {
	Datetime string `json:"datetime"`
	Used     string `json:"used"`
}

// lostPageDTO 是失物招领分页结果；记录为空时 data 为 null。total_page_num 是浮点数（旧版用 math.Ceil 计算）。
type lostPageDTO struct {
	Data         []lostRecordDTO `json:"data" extensions:"x-nullable"`
	TotalPageNum float64         `json:"total_page_num"`
}

// supplySpecDTO 是物资的一个规格。
type supplySpecDTO struct {
	ID    int    `json:"id"`
	Spec  string `json:"spec"`
	Stock uint   `json:"stock"`
}

// supplyGroupDTO 是按名称分组的物资（用户端，组的先后顺序不确定）。
type supplyGroupDTO struct {
	Img   string          `json:"img"`
	Name  string          `json:"name"`
	Specs []supplySpecDTO `json:"specs"`
}

// userThemesDTO 是当前用户可用的主题与当前选择；没有可用主题时 theme_list 为 null。
type userThemesDTO struct {
	CurrentThemeDarkID int              `json:"current_theme_dark_id"`
	CurrentThemeID     int              `json:"current_theme_id"`
	ThemeList          []formatThemeDTO `json:"theme_list" extensions:"x-nullable"`
}

// 以下信封用于 data 为可能是 null 的列表的接口：列表为 nil 时旧版输出 null（swag 的 Envelope{data=[]X} 无法标记 x-nullable）。

// AppListListEnvelope 是 data 为 []appListDTO（可能为 null）的信封。
type AppListListEnvelope struct {
	Code int          `json:"code" example:"1"`
	Msg  string       `json:"msg" example:"OK"`
	Data []appListDTO `json:"data" extensions:"x-nullable"`
}

// AnnouncementListEnvelope 是 data 为 []announcementDTO（可能为 null）的信封。
type AnnouncementListEnvelope struct {
	Code int               `json:"code" example:"1"`
	Msg  string            `json:"msg" example:"OK"`
	Data []announcementDTO `json:"data" extensions:"x-nullable"`
}

// LessonListEnvelope 是 data 为 []lessonDTO（可能为 null）的信封。
type LessonListEnvelope struct {
	Code int         `json:"code" example:"1"`
	Msg  string      `json:"msg" example:"OK"`
	Data []lessonDTO `json:"data" extensions:"x-nullable"`
}

// QaListEnvelope 是 data 为 []qaDTO（可能为 null）的信封。
type QaListEnvelope struct {
	Code int     `json:"code" example:"1"`
	Msg  string  `json:"msg" example:"OK"`
	Data []qaDTO `json:"data" extensions:"x-nullable"`
}

// LostKindListEnvelope 是 data 为 []lostKindDTO（可能为 null）的信封。
type LostKindListEnvelope struct {
	Code int           `json:"code" example:"1"`
	Msg  string        `json:"msg" example:"OK"`
	Data []lostKindDTO `json:"data" extensions:"x-nullable"`
}

// NoticeListEnvelope 是 data 为 []noticeDTO（可能为 null）的信封。
type NoticeListEnvelope struct {
	Code int         `json:"code" example:"1"`
	Msg  string      `json:"msg" example:"OK"`
	Data []noticeDTO `json:"data" extensions:"x-nullable"`
}

// SupplyGroupListEnvelope 是 data 为 []supplyGroupDTO（可能为 null）的信封。
type SupplyGroupListEnvelope struct {
	Code int              `json:"code" example:"1"`
	Msg  string           `json:"msg" example:"OK"`
	Data []supplyGroupDTO `json:"data" extensions:"x-nullable"`
}

// CardRecordListEnvelope 是 data 为 []cardRecordDTO（可能为 null）的信封。
type CardRecordListEnvelope struct {
	Code int             `json:"code" example:"1"`
	Msg  string          `json:"msg" example:"OK"`
	Data []cardRecordDTO `json:"data" extensions:"x-nullable"`
}

// ElecRechargeListEnvelope 是 data 为 []elecRechargeDTO（可能为 null）的信封。
type ElecRechargeListEnvelope struct {
	Code int               `json:"code" example:"1"`
	Msg  string            `json:"msg" example:"OK"`
	Data []elecRechargeDTO `json:"data" extensions:"x-nullable"`
}

// ElecUsageListEnvelope 是 data 为 []elecUsageDTO（可能为 null）的信封。
type ElecUsageListEnvelope struct {
	Code int            `json:"code" example:"1"`
	Msg  string         `json:"msg" example:"OK"`
	Data []elecUsageDTO `json:"data" extensions:"x-nullable"`
}

// adminBindStatusDTO 是管理端查询的学生绑定状态。
type adminBindStatusDTO struct {
	OauthStatus bool `json:"oauth_status"`
	ZfStatus    bool `json:"zf_status"`
}

// allThemesDTO 是全部主题；没有主题时 theme_list 为 null。
type allThemesDTO struct {
	ThemeList []formatThemeDTO `json:"theme_list" extensions:"x-nullable"`
}

// invalidStudentIDsDTO 是授权时不存在的学号（按请求顺序，可重复）；全部有效时为 null。
type invalidStudentIDsDTO struct {
	InvalidStudentIDs []string `json:"invalid_student_ids" extensions:"x-nullable"`
}

// themeNamesDTO 是学号可用的主题名称；没有时为 null。
type themeNamesDTO struct {
	ThemeName []string `json:"theme_name" extensions:"x-nullable"`
}

// adminRecordPageDTO 是管理端借用记录分页结果。total_page_num 是浮点数（旧版用 math.Ceil 计算）。
type adminRecordPageDTO struct {
	Data         []adminRecordDTO `json:"data"`
	TotalPageNum float64          `json:"total_page_num"`
}

// adminSupplySpecDTO 是管理端物资规格（含已借出数量）。
type adminSupplySpecDTO struct {
	Borrowed uint   `json:"borrowed"`
	ID       int    `json:"id"`
	Spec     string `json:"spec"`
	Stock    uint   `json:"stock"`
}

// adminSupplyGroupDTO 是管理端按名称分组的物资（组的先后顺序不确定）。
type adminSupplyGroupDTO struct {
	Campus uint8                `json:"campus"`
	Img    string               `json:"img"`
	Name   string               `json:"name"`
	Specs  []adminSupplySpecDTO `json:"specs"`
}

// AdminSupplyGroupListEnvelope 是 data 为 []adminSupplyGroupDTO（可能为 null）的信封。
type AdminSupplyGroupListEnvelope struct {
	Code int                   `json:"code" example:"1"`
	Msg  string                `json:"msg" example:"OK"`
	Data []adminSupplyGroupDTO `json:"data" extensions:"x-nullable"`
}
