package config

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// AppDir 应用基础目录,所有相对路径(uploads/exports/logs/rules 等)基于此解析。
// 打包运行时为 exe 所在目录,开发模式(go run / wails dev)回退到当前工作目录。
var AppDir string

// Config 全局配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Log      LogConfig      `mapstructure:"log"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Rules    RulesConfig    `mapstructure:"rules"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	UploadDir    string `mapstructure:"uploadDir"`
	MaxFileSize  int64  `mapstructure:"maxFileSize"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	LogDir     string `mapstructure:"logDir"`
	MaxSize    int    `mapstructure:"maxSize"`
	MaxBackups int    `mapstructure:"maxBackups"`
	MaxAge     int    `mapstructure:"maxAge"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	DataDir    string `mapstructure:"dataDir"`
	ExportDir  string `mapstructure:"exportDir"`
}

// RulesConfig 规则配置
type RulesConfig struct {
	BuiltinDir string `mapstructure:"builtinDir"`
	CustomDir  string `mapstructure:"customDir"`
	AutoReload bool   `mapstructure:"autoReload"`
}

// GlobalConfig 全局配置实例
var GlobalConfig *Config

// InitConfig 初始化配置
// configPath 非空时使用指定配置文件;否则依次搜索 exe 所在目录、当前工作目录、./config。
// 配置文件缺失不阻断启动(回退默认值),仅解析失败/IO 错误才返回错误,
// 保证打包后的 exe 在任意目录双击均可启动。
func InitConfig(configPath string) error {
	// 解析应用基础目录:优先 exe 所在目录,失败回退当前工作目录
	AppDir = resolveAppDir()

	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		// 优先搜索 exe 所在目录,再回退当前工作目录
		viper.AddConfigPath(AppDir)
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	}

	// 设置默认值
	setDefaults()

	// 读取配置文件;ConfigFileNotFoundError 视为缺失,使用默认值继续
	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return err
		}
		// 配置文件缺失,忽略错误,沿用默认值
	}

	// 解析配置
	GlobalConfig = &Config{}
	if err := viper.Unmarshal(GlobalConfig); err != nil {
		return err
	}

	// 将相对路径解析为基于 AppDir 的绝对路径,避免双击运行时 CWD 不确定导致写入失败
	resolvePaths()

	return nil
}

// resolveAppDir 返回 exe 所在目录;开发模式(无可用 exe 路径)回退到当前工作目录
func resolveAppDir() string {
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		if wd, werr := os.Getwd(); werr == nil {
			return wd
		}
		return "."
	}
	// 取 exe 目录;兼容 go run 的临时可执行文件(其目录通常无 config.yaml,
	// 仍会回退到 CWD 搜索,因此开发模式不受影响)
	dir := filepath.Dir(exePath)
	return dir
}

// resolvePaths 将配置中的相对目录(uploads/exports/logs/rules 等)解析为 AppDir 下的绝对路径
func resolvePaths() {
	if GlobalConfig == nil {
		return
	}
	GlobalConfig.Server.UploadDir = toAbs(GlobalConfig.Server.UploadDir)
	GlobalConfig.Log.LogDir = toAbs(GlobalConfig.Log.LogDir)
	GlobalConfig.Storage.DataDir = toAbs(GlobalConfig.Storage.DataDir)
	GlobalConfig.Storage.ExportDir = toAbs(GlobalConfig.Storage.ExportDir)
	GlobalConfig.Rules.BuiltinDir = toAbs(GlobalConfig.Rules.BuiltinDir)
	GlobalConfig.Rules.CustomDir = toAbs(GlobalConfig.Rules.CustomDir)
}

// toAbs 将相对路径转为基于 AppDir 的绝对路径;已是绝对路径则原样返回
func toAbs(p string) string {
	if p == "" {
		return p
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(AppDir, p)
}

// setDefaults 设置默认配置
func setDefaults() {
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.uploadDir", "./uploads")
	viper.SetDefault("server.maxFileSize", 104857600) // 100MB

	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.logDir", "./logs")
	viper.SetDefault("log.maxSize", 100)
	viper.SetDefault("log.maxBackups", 10)
	viper.SetDefault("log.maxAge", 30)

	viper.SetDefault("storage.dataDir", "./data")
	viper.SetDefault("storage.exportDir", "./exports")

	viper.SetDefault("rules.builtinDir", "./rules/builtin")
	viper.SetDefault("rules.customDir", "./rules/custom")
	viper.SetDefault("rules.autoReload", true)
}

// GetConfig 获取配置
func GetConfig() *Config {
	return GlobalConfig
}
