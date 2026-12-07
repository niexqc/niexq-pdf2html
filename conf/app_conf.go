package conf

import "github.com/niexqc/nlibs/nyaml"

// AppConf 服务配置。字段与现有 app_conf.yaml 对应，缺省项由 ApplyDefault 补上。
type AppConf struct {
	Server     ServerConf `yaml:"server" hc:"服务器配置"`
	ChromeConf ChromeConf `yaml:"chromeConf" hc:"Chrome配置"`

	SevrReadTimeout    int   `yaml:"sevrReadTimeout" hc:"请求读取超时时间-秒"`
	SevrWriteTimeout   int   `yaml:"sevrWriteTimeout" hc:"响应写入超时时间-秒"`
	SevrIdleTimeout    int   `yaml:"sevrIdleTimeout" hc:"keep-alive连接的空闲超时-秒"`
	MaxConcurrent      int   `yaml:"maxConcurrent" hc:"服务最大并发数"`
	MaxRequestSize     int64 `yaml:"maxRequestSize" hc:"请求限制-MB"`
	MaxMultipartMemory int64 `yaml:"maxMultipartMemory" hc:"全局内存缓冲区限制，超出部分自动写入临时文件-MB"`

	Log nyaml.YamlConfLog `yaml:"log" hc:"日志"`
}

// ServerConf 服务名、端口。路由前缀仍是 /{appName}/pub。
type ServerConf struct {
	AppName        string `yaml:"appName" hc:"服务名称(ContextPath)"`
	ServerPort     int    `yaml:"serverPort" hc:"服务器端口号"`
	GinReleaseMode bool   `yaml:"ginReleaseMode" hc:"是否开启GIN生产模式"`
}

// ChromeConf Chrome 可执行文件和结果目录。
type ChromeConf struct {
	ExecPath string `yaml:"execPath" hc:"Chrome主程序的位置，安装版可不配置"`
	Pdfdir   string `yaml:"pdfdir" hc:"pdf与图片结果目录"`
}

// ApplyDefault 给旧配置文件里没有的项补默认值，避免启动后变成 0。
func ApplyDefault(c *AppConf) {
	if c.Server.AppName == "" {
		c.Server.AppName = "niexq-html2pdf"
	}
	if c.Server.ServerPort == 0 {
		c.Server.ServerPort = 19444
	}
	if c.ChromeConf.Pdfdir == "" {
		c.ChromeConf.Pdfdir = "pdfdir"
	}
	if c.SevrReadTimeout <= 0 {
		c.SevrReadTimeout = 300
	}
	if c.SevrWriteTimeout <= 0 {
		c.SevrWriteTimeout = 300
	}
	if c.SevrIdleTimeout <= 0 {
		c.SevrIdleTimeout = 300
	}
	if c.MaxConcurrent <= 0 {
		c.MaxConcurrent = 50
	}
	if c.MaxRequestSize <= 0 {
		c.MaxRequestSize = 120
	}
	if c.MaxMultipartMemory <= 0 {
		c.MaxMultipartMemory = 32
	}
	if c.Log.LogNamePrefix == "" {
		c.Log.LogNamePrefix = "html2pdf"
		if c.Log.LogLevel == "" {
			c.Log.LogLevel = "info"
		}
		if c.Log.OutMode == 0 {
			c.Log.OutMode = 1
		}
		if c.Log.PrintMethod == 0 {
			c.Log.PrintMethod = 2
		}
	}
}
