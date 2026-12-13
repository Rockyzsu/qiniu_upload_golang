package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"qiniu/audit"
	"qiniu/service"
	"strconv"
)

const PAGENUM = 20

func WalkImages(ctx *gin.Context) {
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "totalImages.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			page := ctx.PostForm("page")
			page_int, err := strconv.Atoi(page)
			if page != "" && (err != nil || page_int < 0) {
				ctx.AbortWithStatus(http.StatusBadRequest)
				return
			}
			imageList := service.Walkaround()
			total := len(imageList)
			if page_int > total/PAGENUM {
				ctx.JSON(http.StatusOK, gin.H{"TotalImage": []string{}, "total_count": total})
				return
			}
			start := page_int * PAGENUM
			end := start + PAGENUM
			if end > total {
				end = total
			}
			ctx.JSON(http.StatusOK, gin.H{"TotalImage": imageList[start:end], "total_count": total})
		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
				"status":   0,
			})
		}
	}
}
