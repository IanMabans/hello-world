package main

import "github.com/beego/beego/v2/server/web"

type MainController struct {
	web.Controller
}

func (c *MainController) Get() {
	c.Ctx.WriteString("Hello, World!")
}

func main() {
	ctrl := &MainController{}
	web.Router("/", ctrl)
	web.Run()
}
