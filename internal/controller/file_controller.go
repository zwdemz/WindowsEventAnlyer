package controller

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"windows-event-analyzer/internal/dao"
	"windows-event-analyzer/internal/dto"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/internal/service"
	"windows-event-analyzer/pkg/logger"

	"go.uber.org/zap"
)

// FileController 文件控制器
type FileController struct {
	evtxDao      *dao.EvtxDao
	parseService *service.ParseService
	eventStore   *service.EventStore
	maxFileSize  int64
}

// NewFileController 创建 FileController
func NewFileController(evtxDao *dao.EvtxDao, parseService *service.ParseService, eventStore *service.EventStore, maxFileSize int64) *FileController {
	return &FileController{
		evtxDao:      evtxDao,
		parseService: parseService,
		eventStore:   eventStore,
		maxFileSize:  maxFileSize,
	}
}

// Upload 导入文件:将用户通过 Wails OpenFileDialog 选择的 evtx 文件流式复制到上传目录
// 入参 filePath:用户选择的源文件绝对路径
// 出参:复制后的文件信息
func (c *FileController) Upload(filePath string) (model.FileInfo, error) {
	// 参数非空校验
	if filePath == "" {
		return model.FileInfo{}, fmt.Errorf("文件路径不能为空")
	}

	// 打开源文件
	src, err := os.Open(filePath)
	if err != nil {
		logger.Error("打开源文件失败", zap.String("path", filePath), zap.Error(err))
		return model.FileInfo{}, fmt.Errorf("打开文件失败")
	}
	defer src.Close()

	// 获取文件大小并校验上限,防止超大文件拖垮内存
	stat, err := src.Stat()
	if err != nil {
		return model.FileInfo{}, fmt.Errorf("获取文件信息失败")
	}
	if stat.Size() > c.maxFileSize {
		return model.FileInfo{}, fmt.Errorf("文件过大,超过限制 %d 字节", c.maxFileSize)
	}

	// 路径穿越防护:仅取文件名,丢弃任何目录部分
	cleanFilename := filepath.Base(filePath)
	if cleanFilename == "." || cleanFilename == ".." || cleanFilename == "/" || cleanFilename == "\\" {
		return model.FileInfo{}, fmt.Errorf("无效的文件名")
	}

	// 校验文件扩展名
	if filepath.Ext(cleanFilename) != ".evtx" {
		return model.FileInfo{}, fmt.Errorf("仅支持 .evtx 文件")
	}

	// 流式复制到上传目录(避免一次性读入内存)
	savedPath, err := c.evtxDao.SaveUploadedFileStreaming(cleanFilename, src)
	if err != nil {
		logger.Error("保存文件失败", zap.Error(err))
		return model.FileInfo{}, fmt.Errorf("保存文件失败")
	}

	// 返回复制后的文件信息
	info, err := c.evtxDao.GetFileInfo(savedPath)
	if err != nil || info == nil {
		return model.FileInfo{}, fmt.Errorf("获取文件信息失败")
	}
	return *info, nil
}

// List 列出上传目录中的所有 evtx 文件
func (c *FileController) List() ([]model.FileInfo, error) {
	files, err := c.evtxDao.ListFiles()
	if err != nil {
		logger.Error("列出文件失败", zap.Error(err))
		return nil, fmt.Errorf("列出文件失败")
	}
	return files, nil
}

// Delete 删除上传目录中的文件
// 入参 filePath:文件列表中返回的文件路径(位于上传目录内)
func (c *FileController) Delete(filePath string) error {
	// 参数非空校验
	if filePath == "" {
		return fmt.Errorf("文件路径不能为空")
	}

	// 归属校验:目标文件必须位于上传目录内,防止路径穿越删除任意文件
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("无效的文件路径")
	}
	absDir, err := filepath.Abs(c.evtxDao.UploadDir())
	if err != nil {
		return fmt.Errorf("无效的上传目录")
	}
	// 使用分隔符前缀匹配,避免 uploads2 之类目录被误判
	if !strings.HasPrefix(absPath+string(filepath.Separator), absDir+string(filepath.Separator)) {
		return fmt.Errorf("非法的文件路径")
	}

	if err := c.evtxDao.DeleteFile(absPath); err != nil {
		logger.Error("删除文件失败", zap.String("path", absPath), zap.Error(err))
		return fmt.Errorf("删除文件失败")
	}
	return nil
}

// Parse 解析 evtx 文件并将事件缓存到事件存储
// 入参 filePath:evtx 文件路径(上传目录内或用户选择的原路径均可)
// 出参:解析结果(文件ID、事件数、耗时)
func (c *FileController) Parse(filePath string) (dto.ParseFileResponse, error) {
	// 参数非空校验
	if filePath == "" {
		return dto.ParseFileResponse{}, fmt.Errorf("文件路径不能为空")
	}

	result, err := c.parseService.ParseFile(filePath)
	if err != nil {
		logger.Error("解析文件失败", zap.String("path", filePath), zap.Error(err))
		// 不泄露内部错误细节
		return dto.ParseFileResponse{}, fmt.Errorf("文件解析失败,请检查文件格式")
	}

	// 缓存事件供查询、进程树、报告等模块使用
	if c.eventStore != nil {
		c.eventStore.StoreEvents(filePath, result.Events)
	}

	return dto.ParseFileResponse{
		FileID:     filepath.Base(filePath),
		EventCount: result.EventCount,
		Duration:   result.Duration,
	}, nil
}
