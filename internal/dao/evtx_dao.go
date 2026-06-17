package dao

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"windows-event-analyzer/internal/model"
	"windows-event-analyzer/pkg/logger"

	"github.com/0xrawsec/golang-evtx/evtx"
	"go.uber.org/zap"
)

// EvtxDao evtx 数据访问对象
type EvtxDao struct {
	uploadDir string
}

// NewEvtxDao 创建 EvtxDao
func NewEvtxDao(uploadDir string) *EvtxDao {
	// 确保上传目录存在
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		logger.Error("创建上传目录失败", zap.Error(err))
	}
	return &EvtxDao{uploadDir: uploadDir}
}

// ParseEvtxFile 解析 evtx 文件
func (d *EvtxDao) ParseEvtxFile(filePath string) ([]model.EventRecord, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 检查文件扩展名
	if filepath.Ext(filePath) != ".evtx" {
		return nil, fmt.Errorf("不支持的文件格式,仅支持 .evtx 文件")
	}

	logger.Info("开始解析 evtx 文件", zap.String("path", filePath))

	// 打开 evtx 文件
	evtxFile, err := evtx.Open(filePath)
	if err != nil {
		logger.Error("打开 evtx 文件失败", zap.Error(err))
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer evtxFile.Close()

	// 解析 evtx
	events := make([]model.EventRecord, 0)
	eventChan := evtxFile.Events()

	// 读取事件
	for event := range eventChan {
		record := d.convertToEventRecord(event, filePath)
		events = append(events, record)
	}

	logger.Info("解析完成", zap.Int("eventCount", len(events)))
	return events, nil
}

// convertToEventRecord 转换 GoEvtxMap 为 model.EventRecord
func (d *EvtxDao) convertToEventRecord(event *evtx.GoEvtxMap, filePath string) model.EventRecord {
	// 提取基本信息(带安全检查)
	eventID := int(event.EventID())
	timeCreated := event.TimeCreated()
	channel := event.Channel()

	level := d.getEventLevel(event)

	// 获取 Provider
	provider := ""
	if providerPath := evtx.Path("Event.System.Provider.Name"); len(providerPath) > 0 {
		if p, err := event.GetString(&providerPath); err == nil {
			provider = p
		}
	}

	// 获取 Computer
	computer := ""
	if computerPath := evtx.Path("Event.System.Computer"); len(computerPath) > 0 {
		if c, err := event.GetString(&computerPath); err == nil {
			computer = c
		}
	}

	// 提取事件数据(转换为 map)
	data := make(map[string]interface{})
	if eventMap := map[string]interface{}(*event); eventMap != nil {
		data = eventMap
	}

	// 渲染消息:离线解析无法获取源机器消息资源 DLL,故以 EventData 结构化字段
	// 拼接为可读细节,并为常见事件 ID 补充中文标题
	message := renderMessage(eventID, data)

	// 生成唯一ID
	id := fmt.Sprintf("%s_%d_%d", computer, eventID, timeCreated.UnixNano())

	return model.EventRecord{
		ID:          id,
		EventID:     eventID,
		TimeCreated: timeCreated,
		Channel:     channel,
		Level:       level,
		Provider:    provider,
		Computer:    computer,
		Message:     message,
		RawXML:      "", // GoEvtxMap 不直接提供 XML
		Data:        data,
		Tags:        make([]string, 0),
		MatchedRules: make([]string, 0),
		Severity:    model.SeverityLow,
		SourceFile:  filePath,
	}
}

// getEventLevel 获取事件级别
func (d *EvtxDao) getEventLevel(event *evtx.GoEvtxMap) string {
	if levelPath := evtx.Path("Event.System.Level"); len(levelPath) > 0 {
		if levelValue, err := event.GetInt(&levelPath); err == nil {
			switch int(levelValue) {
			case 0:
				return "LogAlways"
			case 1:
				return model.LevelCritical
			case 2:
				return model.LevelError
			case 3:
				return model.LevelWarning
			case 4:
				return model.LevelInformation
			case 5:
				return model.LevelVerbose
			}
		}
	}
	return model.LevelInformation
}

// UploadDir 返回上传目录路径,供控制层做路径归属校验
func (d *EvtxDao) UploadDir() string {
	return d.uploadDir
}

// GetFileInfo 获取文件信息
func (d *EvtxDao) GetFileInfo(filePath string) (*model.FileInfo, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	return &model.FileInfo{
		ID:         filepath.Base(filePath),
		Name:       filepath.Base(filePath),
		Path:       filePath,
		Size:       fileInfo.Size(),
		UploadedAt: fileInfo.ModTime(),
		EventCount: 0,
		IsParsed:   false,
	}, nil
}

// SaveUploadedFile 保存上传的文件
func (d *EvtxDao) SaveUploadedFile(filename string, data []byte) (string, error) {
	filePath := filepath.Join(d.uploadDir, filename)

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		logger.Error("保存上传文件失败", zap.Error(err))
		return "", err
	}

	logger.Info("文件已保存", zap.String("path", filePath))
	return filePath, nil
}

// SaveUploadedFileStreaming 流式保存上传的文件(避免内存炸弹)
func (d *EvtxDao) SaveUploadedFileStreaming(filename string, src io.Reader) (string, error) {
	filePath := filepath.Join(d.uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		logger.Error("创建文件失败", zap.Error(err))
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		logger.Error("保存上传文件失败", zap.Error(err))
		return "", err
	}

	logger.Info("文件已保存(流式)", zap.String("path", filePath))
	return filePath, nil
}

// ListFiles 列出所有文件
func (d *EvtxDao) ListFiles() ([]model.FileInfo, error) {
	files := make([]model.FileInfo, 0)

	err := filepath.Walk(d.uploadDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".evtx" {
			files = append(files, model.FileInfo{
				ID:         filepath.Base(path),
				Name:       filepath.Base(path),
				Path:       path,
				Size:       info.Size(),
				UploadedAt: info.ModTime(),
				EventCount: 0,
				IsParsed:   false,
			})
		}

		return nil
	})

	if err != nil {
		logger.Error("列出文件失败", zap.Error(err))
		return nil, err
	}

	return files, nil
}

// DeleteFile 删除文件
func (d *EvtxDao) DeleteFile(filePath string) error {
	if err := os.Remove(filePath); err != nil {
		logger.Error("删除文件失败", zap.Error(err))
		return err
	}

	logger.Info("文件已删除", zap.String("path", filePath))
	return nil
}

// eventIDTitles 常见 Windows 事件 ID 的中文标题。
// EVTX 原始消息文本依赖源机器的消息资源 DLL,离线解析无法获取,
// 故为高频事件 ID 提供友好标题,其余事件以 EventData 字段细节代替。
var eventIDTitles = map[int]string{
	// 系统启动/关机
	12:  "系统启动",
	13:  "系统关闭",
	26:  "系统时间变更",
	32:  "系统启动(事件日志)",
	41:  "系统异常重启",
	// 蓝屏/崩溃/意外关机
	1001: "应用程序崩溃或蓝屏(BugCheck)",
	6008: "意外关机",
	6005: "事件日志服务启动",
	6006: "事件日志服务停止",
	6009: "系统版本信息",
	// 启动慢/启动异常
	100:  "启动性能事件",
	101:  "启动性能事件(磁盘)",
	219:  "驱动安装/加载延迟",
	7000: "服务启动失败",
	7001: "服务停止失败",
	7023: "服务执行出错",
	7024: "服务执行出错(特定错误)",
	7031: "服务意外终止",
	7034: "服务意外停止",
	7045: "服务安装(非交互)",
	// 安全审计
	1102: "安全审计日志被清除",
	4719: "系统审计策略变更",
	// 登录/认证(安全日志)
	4624: "登录成功",
	4625: "登录失败",
	4634: "账户注销",
	4648: "使用显式凭证登录",
	4672: "特权账户登录",
	4768: "Kerberos 票据请求(TGT)",
	4769: "Kerberos 服务票据请求",
	4771: "Kerberos 预身份验证失败",
	4776: "NTLM 身份验证",
	4820: "设备防护策略变更",
	// 账户/权限变更(安全日志)
	4720: "用户账户创建",
	4722: "用户账户启用",
	4723: "尝试更改账户密码",
	4724: "尝试重置账户密码",
	4726: "用户账户删除",
	4728: "成员加入全局安全组",
	4732: "成员加入本地安全组",
	4738: "用户账户更改",
	4740: "用户账户锁定",
	4767: "用户账户解除锁定",
	4781: "账户名称变更",
	// 进程/任务/服务
	4688: "进程创建",
	4689: "进程退出",
	4697: "服务安装",
	4698: "计划任务创建",
	4699: "计划任务删除",
	4702: "计划任务更新",
	// 应用程序异常
	1000: "应用程序崩溃",
	1026: "应用程序错误(.NET)",
	// 系统更新
	8001:  "Windows 更新安装",
	10001: "系统更新结果",
}

// renderMessage 离线渲染事件消息:常见事件 ID 加中文标题,并拼接 EventData 字段为可读细节。
func renderMessage(eventID int, data map[string]interface{}) string {
	var sb strings.Builder
	// 标题
	if title, ok := eventIDTitles[eventID]; ok {
		sb.WriteString("【" + title + "】")
	}
	// EventData 字段细节
	details := renderEventData(extractEventDataMap(data))
	if details != "" {
		if sb.Len() > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(details)
	}
	return sb.String()
}

// extractEventDataMap 从事件 map 中提取 EventData 子表(用反射兼容 golang-evtx 命名 map 类型)
func extractEventDataMap(data map[string]interface{}) map[string]interface{} {
	event := mapValue(data, "Event")
	if event == nil {
		return nil
	}
	return mapValue(event, "EventData")
}

// mapValue 取 map 中指定键的值并转为标准 map(兼容 GoEvtxMap 命名类型)
func mapValue(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	return toMap(v)
}

// toMap 将任意值转为标准 map[string]interface{}(用反射兼容 golang-evtx 的命名 map 类型)
func toMap(v interface{}) map[string]interface{} {
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Map {
		out := make(map[string]interface{})
		for _, k := range rv.MapKeys() {
			out[fmt.Sprint(k.Interface())] = rv.MapIndex(k).Interface()
		}
		return out
	}
	return nil
}

// renderEventData 将 EventData 渲染为 "字段: 值 | 字段: 值" 形式的可读文本
func renderEventData(ed map[string]interface{}) string {
	if ed == nil {
		return ""
	}
	// 按字段名排序,保证输出稳定
	keys := make([]string, 0, len(ed))
	for k := range ed {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		s := formatValue(ed[k])
		if s == "" {
			continue
		}
		// Binary 字段过长时截断,避免消息被冗长十六进制淹没
		if k == "Binary" && len(s) > 48 {
			s = s[:48] + "..."
		}
		parts = append(parts, k+": "+s)
	}
	return strings.Join(parts, " | ")
}

// formatValue 递归格式化事件数据值为可读字符串(兼容 golang-evtx 命名类型,用反射统一处理)
func formatValue(v interface{}) string {
	if v == nil {
		return ""
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Slice, reflect.Array:
		// 数组类型(如无名字段 Data[]):用逗号连接各元素
		parts := make([]string, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			if s := formatValue(rv.Index(i).Interface()); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	case reflect.Map:
		// 嵌套 map:以 键=值 形式连接
		parts := make([]string, 0, rv.Len())
		for _, k := range rv.MapKeys() {
			if s := formatValue(rv.MapIndex(k).Interface()); s != "" {
				parts = append(parts, fmt.Sprint(k.Interface())+"="+s)
			}
		}
		return strings.Join(parts, "; ")
	default:
		return fmt.Sprintf("%v", v)
	}
}
