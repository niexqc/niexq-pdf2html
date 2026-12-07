package main

import (
	"flag"
	"fmt"
	"niexq-html2pdf/bootstrap"
	"niexq-html2pdf/conf"

	"github.com/niexqc/nlibs/nerror"
	"github.com/niexqc/nlibs/ntools"
	"github.com/niexqc/nlibs/nyaml"
)

func main() {
	cnfFileName := "app_conf.yaml"
	flag.StringVar(&cnfFileName, "cnf", cnfFileName, "配置文件")
	flag.Parse()

	fmt.Println("配置文件:", cnfFileName)
	cnf, err := nyaml.OnlyLoadYamlConf[conf.AppConf](cnfFileName)
	if err != nil {
		panic(nerror.NewRunTimeErrorWithError("无法加载配置文件", err))
	}
	conf.ApplyDefault(cnf)

	ntools.SlogConf(cnf.Log.LogNamePrefix, cnf.Log.LogLevel, cnf.Log.OutMode, cnf.Log.PrintMethod)
	defer ntools.SlogClose()

	app := bootstrap.NewApp(cnf)
	app.NginConfRouter(cnf)
	app.ServerStart(cnf)
}
