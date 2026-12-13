package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"qiniu/audit"
	"qiniu/service"
	"strconv"
	"strings"
)

// 临时粘贴板
func CopyTextIndex(ctx *gin.Context) {
	//上传　前台
	ctx.HTML(http.StatusOK, "paste.html", nil)
}

func HandlerCopyContent(ctx *gin.Context) {
	// 上传文本后台
	result := ctx.PostForm("result")
	result = strings.Trim(result, "")
	ret := service.UpdateContent(result)
	if ret {
		ctx.JSON(http.StatusOK, gin.H{"result": "passed", "code": 0})
	} else {
		ctx.JSON(http.StatusOK, gin.H{"result": "failed", "code": 1})
	}
}

// 临时粘贴板
func GetHistoryText(ctx *gin.Context) {
	//　获取历史记录
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "listtext.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		count := ctx.PostForm("count")
		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			size, sizeErr := strconv.Atoi(count)
			page, pageErr := strconv.Atoi(ctx.DefaultPostForm("page", "1"))
			if sizeErr != nil || pageErr != nil || size < 1 || size > 100 || page < 1 {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"ret_data": nil,
				})
				return
			}
			ret, total, current, err := service.GetTextHistory(page, size)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"ret_data": nil})
				return
			}
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data":     ret,
				"total_count":  total,
				"current_page": current,
			})

		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
			})
		}
	}
}
