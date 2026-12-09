// Package imageupload 实现失物招领图片上传的转码与保存：PNG 先转为 JPEG，再以质量 40 重新编码为 ./img/<uuid>.jpg。
// 文件操作顺序、临时文件的保留与删除、句柄的关闭方式都与旧版 lostAndFoundRecordController.UploadImg 逐行一致。
package imageupload

import (
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path"
	"strings"
)

// ErrImageType 包装解码或编码失败（旧版 apiException.ImgTypeError）。
var ErrImageType = errors.New("image type error")

// Service 把 ./tmp 中已保存的上传文件转换为 ./img 中的 JPEG。
type Service interface {
	// Convert 处理 ./tmp/<filename>，返回 ./img 中的新文件名；失败时返回包装 ErrImageType 的错误。
	Convert(filename string) (string, error)
}

// service 是图片上传的实现。
type service struct {
	newName func() string // 生成不含扩展名的文件名（旧版 uuid.NewString）
}

// NewService 创建图片上传服务。
func NewService(newName func() string) Service {
	return &service{newName: newName}
} // 创建图片上传服务

// typeError 记录到标准输出（与旧版 fmt.Println 一致）并包装为 ErrImageType。
func typeError(err error) error {
	fmt.Println(err)
	return fmt.Errorf("%w: %w", ErrImageType, err)
} // 包装图片类型错误

func (s *service) Convert(filename string) (string, error) {
	imgName := filename
	file, _ := os.Open("./tmp/" + imgName)
	buffer := make([]byte, 512)
	_, _ = file.Read(buffer)
	contentType := http.DetectContentType(buffer)
	file.Close()
	file, _ = os.Open("./tmp/" + imgName)
	defer file.Close() // 与旧版相同：只关闭此处打开的句柄，后续重新打开的句柄不在此关闭
	base := strings.TrimSuffix(filename, path.Ext(path.Base(filename)))
	if contentType == "image/png" {
		newTypeName := "./tmp/" + base + ".png"
		_ = os.Rename("./tmp/"+imgName, newTypeName)
		imgNew, err := png.Decode(file)
		if err != nil {
			return "", typeError(err)
		}
		out, err := os.Create("./tmp/" + base + ".jpg")
		if err != nil {
			return "", typeError(err)
		}
		defer out.Close()
		err = jpeg.Encode(out, imgNew, &jpeg.Options{Quality: 95})
		if err != nil {
			return "", typeError(err)
		}
		_ = os.Remove(newTypeName)
		imgName = base + ".jpg"
		file.Close()
		file, _ = os.Open("./tmp/" + imgName)
	}
	imgNew, err := jpeg.Decode(file)
	if err != nil {
		return "", typeError(err)
	}
	fileName := s.newName() + ".jpg"
	output, _ := os.Create("./img/" + fileName)
	defer output.Close()
	err = jpeg.Encode(output, imgNew, &jpeg.Options{Quality: 40})
	if err != nil {
		return "", typeError(err)
	}
	_ = os.Remove("./tmp/" + imgName)
	return fileName, nil
} // 转码并保存上传的图片
