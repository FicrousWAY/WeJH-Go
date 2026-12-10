package legacy

import (
	"errors"
	"os"

	"wejh-go/app/apiException"
	"wejh-go/app/application/supplies"
	"wejh-go/app/application/user"
	"wejh-go/app/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// suppliesRecordForm 与旧版 SuppliesRecordForm 一致（含 binding 规则）。
type suppliesRecordForm struct {
	StudentID    string `json:"student_id" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Gender       string `json:"gender" binding:"required"`
	College      string `json:"college" binding:"required"`
	Dormitory    string `json:"dormitory" binding:"required"`
	Contact      string `json:"contact" binding:"required"`
	Kind         string `json:"kind" binding:"required"`
	SuppliesName string `json:"supplies_name" binding:"required"`
	Spec         string `json:"spec" binding:"required"`
	Campus       uint8  `json:"campus" binding:"required"`
	Count        uint   `json:"count" binding:"required"`
}

// excelQuery 与旧版 GetExcelData 一致。
type excelQuery struct {
	Campus uint8 `form:"campus" binding:"required"`
}

// InsertSuppliesRecord 适配 POST /api/stuac/supplies-borrow/supplies-import。
//
//	@Summary		导入借用记录
//	@Description	库存不足返回 200520。已存联系方式无法解密时旧版 panic，返回 HTTP 500 且正文为空。成功时 data 为 null。
//	@Tags			stuac
//	@Accept			json
//	@Produce		json
//	@Param			body	body		suppliesRecordForm	true	"借用记录"
//	@Success		200		{object}	Envelope
//	@Failure		500		{string}	string	"旧版 panic：HTTP 500，正文为空"
//	@x-error-codes	[200404,200500,200501,200502,200503,200520]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-import [post]
func InsertSuppliesRecord(svc supplies.ImportExportService, users user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var postForm suppliesRecordForm
		if err := c.ShouldBindJSON(&postForm); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity, ok := checkSuppliesAdmin(c, users)
		if !ok {
			return
		}
		err := svc.Import(c, identity, supplies.ImportCommand{StudentID: postForm.StudentID, Name: postForm.Name, Gender: postForm.Gender,
			College: postForm.College, Dormitory: postForm.Dormitory, Contact: postForm.Contact, Kind: postForm.Kind,
			SuppliesName: postForm.SuppliesName, Spec: postForm.Spec, Campus: postForm.Campus, Count: postForm.Count})
		switch {
		case errors.Is(err, supplies.ErrStockNotEnough):
			apiException.AbortWithException(c, apiException.StockNotEnough, nil)
		case errors.Is(err, supplies.ErrFormalSupplyMissing):
			apiException.AbortWithException(c, apiException.ServerError, nil)
		case err != nil:
			apiException.AbortWithException(c, apiException.ServerError, err)
		default:
			utils.JsonSuccessResponse(c, nil)
		}
	} // 导入借用记录
} // 适配旧版导入借用记录

// ExportSuppliesRecord 适配 GET /api/stuac/supplies-borrow/supplies-export?campus=。
// 表格的样式、列宽、表头与单元格内容与旧版逐行一致；文件保存在 ./files，返回文件 URL 前缀加文件名。
//
//	@Summary		导出借用记录
//	@Description	生成 Excel 文件，data 为文件地址。
//	@Tags			stuac
//	@Produce		json
//	@Param			campus	query		int	true	"校区"
//	@Success		200		{object}	Envelope{data=string}
//	@x-error-codes	[200404,200500,200501,200502,200503]
//	@x-auth			"stuac"
//	@x-init-state	"initialized"
//	@Router			/stuac/supplies-borrow/supplies-export [get]
func ExportSuppliesRecord(svc supplies.ImportExportService, users user.Service, fileURLPrefix func() string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var data excelQuery
		if err := c.ShouldBindQuery(&data); err != nil {
			apiException.AbortWithException(c, apiException.ParamError, err)
			return
		}
		identity := *suppliesIdentity(c, users)
		rows, err := svc.ExportRows(c, identity, data.Campus)
		if errors.Is(err, supplies.ErrNotSuppliesAdmin) {
			apiException.AbortWithException(c, apiException.NotAdmin, nil)
			return
		}
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		fileName, err := writeBorrowExcel(rows)
		if err != nil {
			apiException.AbortWithException(c, apiException.ServerError, err)
			return
		}
		utils.JsonSuccessResponse(c, fileURLPrefix()+fileName)
	} // 导出借用记录
} // 适配旧版导出借用记录

// writeBorrowExcel 生成借用记录表并保存到 ./files/<uuid>.xlsx，返回文件名。
func writeBorrowExcel(rows []supplies.ExportRow) (string, error) {
	campusMap := map[uint8]string{1: "朝晖", 2: "屏峰", 3: "莫干山"}
	statusMap := map[int]string{3: "借用中", 4: "已归还"}
	f := excelize.NewFile()
	streamWriter, err := f.NewStreamWriter("Sheet1")
	if err != nil {
		return "", err
	}
	if err := streamWriter.SetColWidth(1, 20, 15); err != nil {
		return "", err
	}
	if err := streamWriter.SetColWidth(5, 5, 25); err != nil {
		return "", err
	}
	if err := streamWriter.SetColWidth(14, 16, 25); err != nil {
		return "", err
	}
	styleID, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#DFEBF6"}, Pattern: 1},
	})
	if err != nil {
		return "", err
	}
	if err := streamWriter.SetRow("A1", []interface{}{
		excelize.Cell{Value: "学生借用记录表", StyleID: styleID},
	}, excelize.RowOpts{Height: 30, Hidden: false}); err != nil {
		return "", err
	}
	if err := streamWriter.MergeCell("A1", "P1"); err != nil {
		return "", err
	}
	header := []interface{}{}
	for _, cell := range []string{
		"申请ID", "姓名", "性别", "学号", "学院", "寝室号", "联系方式", "校区", "物资名称", "种类", "规格", "借用数量", "状态", "申请时间", "借用时间", "归还时间",
	} {
		header = append(header, cell)
	}
	if err := streamWriter.SetRow("A2", header); err != nil {
		return "", err
	}
	for rowID, row := range rows {
		record := row.Record
		campus := campusMap[record.Campus]
		status := statusMap[record.Status]
		applyTime := ""
		if !record.ApplyTime.IsZero() {
			applyTime = record.ApplyTime.Format("2006-01-02 15:04:05")
		}
		borrowTime := ""
		if !record.BorrowTime.IsZero() {
			borrowTime = record.BorrowTime.Format("2006-01-02 15:04:05")
		}
		returnTime := ""
		if !record.ReturnTime.IsZero() {
			returnTime = record.ReturnTime.Format("2006-01-02 15:04:05")
		}
		values := []interface{}{
			record.ID, record.Name, record.Gender, record.StudentID, record.College, record.Dormitory,
			record.Contact, campus, row.Supply.Name, row.Supply.Kind, row.Supply.Spec, record.Count,
			status, applyTime, borrowTime, returnTime,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowID+3)
		if err := streamWriter.SetRow(cell, values); err != nil {
			return "", err
		}
	}
	if err := streamWriter.Flush(); err != nil {
		return "", err
	}
	fileName := uuid.NewString() + ".xlsx"
	if _, err := os.Stat("./files"); os.IsNotExist(err) {
		if err := os.Mkdir("./files", 0755); err != nil {
			return "", err
		}
	}
	if err := f.SaveAs("./files/" + fileName); err != nil {
		return "", err
	}
	return fileName, nil
} // 生成借用记录 Excel
