package controller

import (
	"errors"
	"html/template"
	"net/http"

	"markdown-browser/service"
	"markdown-browser/util"

	"github.com/gin-gonic/gin"
)

func ViewMarkdown(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		c.HTML(http.StatusBadRequest, "view.html", gin.H{
			"Content": template.HTML("<p>缺少 path 参数</p>"),
		})
		return
	}

	html, err := service.RenderMarkdown(path)
	if err != nil {
		status := http.StatusInternalServerError
		message := "渲染失败"

		switch {
		case errors.Is(err, util.ErrPathNotAbs),
			errors.Is(err, util.ErrInvalidExt),
			errors.Is(err, util.ErrPathIsDir):
			status = http.StatusBadRequest
			message = err.Error()
		case errors.Is(err, util.ErrFileNotFound):
			status = http.StatusNotFound
			message = "文件不存在"
		}

		c.HTML(status, "view.html", gin.H{
			"Content": template.HTML("<p>" + message + "</p>"),
		})
		return
	}

	c.HTML(http.StatusOK, "view.html", gin.H{
		"Content": template.HTML(html),
	})
}
