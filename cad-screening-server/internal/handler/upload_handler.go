package handler

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"

	"cad-screening/internal/middleware"
	"cad-screening/internal/model"
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UploadHandler struct {
	DB            *gorm.DB
	UploadDir     string
	PublicBase    string
	ScreeningSvc  *service.ScreeningService
}

// Upload 通用上传 -> /static/{uuid}.ext
func (h *UploadHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, 400, "请选择文件")
		return
	}
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".bin"
	}
	name := uuid.New().String() + ext
	_ = os.MkdirAll(h.UploadDir, 0755)
	dst := filepath.Join(h.UploadDir, name)
	if err := saveFormFile(file, dst); err != nil {
		response.Fail(c, 500, "保存失败")
		return
	}
	urlPath := "/static/" + name
	response.OK(c, gin.H{
		"path":     urlPath,
		"url":      h.PublicBase + urlPath,
		"filename": file.Filename,
		"size":     file.Size,
	})
}

// UploadScreeningImage 关联筛查记录
func (h *UploadHandler) UploadScreeningImage(c *gin.Context) {
	sid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效筛查 ID")
		return
	}
	eye, _ := strconv.Atoi(c.PostForm("eye_side"))
	imgType, _ := strconv.Atoi(c.PostForm("image_type"))
	if eye != 1 && eye != 2 {
		response.Fail(c, 400, "eye_side 应为 1(左) 或 2(右)")
		return
	}
	if imgType < 1 || imgType > 3 {
		response.Fail(c, 400, "image_type 应为 1=OCT 2=OCTA 3=Projection")
		return
	}
	ctx, err := loadAccessContext(h.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	if !h.ScreeningSvc.CanAccessScreening(sid, ctx) {
		response.Fail(c, 403, "无权上传该筛查影像")
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, 400, "请选择文件")
		return
	}
	var sc model.ScreeningRecord
	if err := h.DB.First(&sc, sid).Error; err != nil {
		response.Fail(c, 404, "筛查记录不存在")
		return
	}
	// 状态保护：>= StatusProcessing(2) 时锁定
	if sc.Status >= 2 {
		response.Fail(c, 423, "筛查已进入分析阶段，影像已锁定不可修改")
		return
	}
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".png"
	}
	name := fmt.Sprintf("s%d_%s%s", sid, uuid.New().String(), ext)
	_ = os.MkdirAll(h.UploadDir, 0755)
	dst := filepath.Join(h.UploadDir, name)
	if err := saveFormFile(file, dst); err != nil {
		response.Fail(c, 500, "保存失败")
		return
	}
	urlPath := "/static/" + name
	size := file.Size
	uid, _ := c.Get(middleware.CtxUserIDKey)
	var up *int64
	if id, ok := uid.(int64); ok {
		up = &id
	}

	// 同槽位（同 eye_side + image_type）已存在的图片：先删旧的，避免一个槽位多张
	var olds []model.RetinalImage
	_ = h.DB.Where("screening_id = ? AND eye_side = ? AND image_type = ?", sid, eye, imgType).Find(&olds).Error
	for _, old := range olds {
		_ = os.Remove(filepath.Join(h.UploadDir, filepath.Base(old.FilePath)))
		_ = h.DB.Delete(&old).Error
	}

	ri := model.RetinalImage{
		PatientID:   sc.PatientID,
		ScreeningID: &sid,
		EyeSide:     int8(eye),
		ImageType:   int8(imgType),
		FilePath:    urlPath,
		FileName:    &file.Filename,
		FileSize:    &size,
		UploadedBy:  up,
	}
	if err := h.DB.Create(&ri).Error; err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{
		"id":        ri.ID,
		"path":      urlPath,
		"file_path": urlPath, // 与详情接口保持一致字段名
		"url":       h.PublicBase + urlPath,
	})
}

// DeleteScreeningImage 删除一张筛查影像。
// 状态保护：>= StatusProcessing(2) 时锁定。
func (h *UploadHandler) DeleteScreeningImage(c *gin.Context) {
	sid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效筛查 ID")
		return
	}
	imgID, err := strconv.ParseInt(c.Param("img_id"), 10, 64)
	if err != nil {
		response.Fail(c, 400, "无效图像 ID")
		return
	}
	ctx, err := loadAccessContext(h.DB, c)
	if err != nil {
		response.Fail(c, 401, "未授权")
		return
	}
	if !h.ScreeningSvc.CanAccessScreening(sid, ctx) {
		response.Fail(c, 403, "无权操作该筛查")
		return
	}
	var sc model.ScreeningRecord
	if err := h.DB.First(&sc, sid).Error; err != nil {
		response.Fail(c, 404, "筛查记录不存在")
		return
	}
	if sc.Status >= 2 {
		response.Fail(c, 423, "筛查已进入分析阶段，影像已锁定不可删除")
		return
	}
	var img model.RetinalImage
	if err := h.DB.Where("id = ? AND screening_id = ?", imgID, sid).First(&img).Error; err != nil {
		response.Fail(c, 404, "图像不存在")
		return
	}
	// 删除磁盘文件
	_ = os.Remove(filepath.Join(h.UploadDir, filepath.Base(img.FilePath)))
	// 删除数据库记录
	if err := h.DB.Delete(&img).Error; err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted_id": imgID})
}

func saveFormFile(fh *multipart.FileHeader, dst string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}
