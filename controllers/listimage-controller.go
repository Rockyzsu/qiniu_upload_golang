package controllers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"qiniu/audit"
	"qiniu/service"
	"strconv"
)

// 上传记录
func ListImageHistory(ctx *gin.Context) {
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "imageList.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		count := ctx.PostForm("count")
		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			count_int, err := strconv.Atoi(count)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"ret_data": nil,
					"status":   0,
				})
				return
			}
			hist := service.GetImageRecord(count_int)

			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": hist,
				"status":   1,
			})

		} else {
			fmt.Println("error")
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
				"status":   0,
			})
		}

	}
}

func ListFavHistory(ctx *gin.Context) {
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "imageListFav.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		count := ctx.PostForm("count")
		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			count_int, err := strconv.Atoi(count)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"ret_data": nil,
					"status":   0,
				})
				return
			}
			hist := service.GetImageRecordFav(count_int)

			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": hist,
				"status":   1,
			})

		} else {
			fmt.Println("error")
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
				"status":   0,
			})
		}

	}
}

func ListImageHistoryPageV2(ctx *gin.Context) {
	//根据个数来查询
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "imageListV2.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		count := ctx.PostForm("count")
		page := ctx.PostForm("page") //所有的数据
		page_int := 1

		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			count_int, err := strconv.Atoi(count)

			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"ret_data": nil,
					"status":   0,
				})
				return
			}
			if page != "" {
				page_int, err = strconv.Atoi(page)
			}
			if err != nil || page_int < 1 || count_int < 1 {
				ctx.AbortWithStatus(http.StatusBadRequest)
				return
			}
			total_count := service.TotalCount()
			if total_count == 0 || page_int-1 > (total_count-1)/count_int {
				ctx.JSON(http.StatusOK, gin.H{"status": -1})
				return
			}

			page_count := total_count - (page_int-1)*count_int
			if count_int > page_count {
				count_int = page_count
			}
			hist := service.GetImageRecordByCount(page_count, count_int)
			var reversed_hist service.HIST
			for i := len(hist) - 1; i >= 0; i-- {
				reversed_hist = append(reversed_hist, hist[i])
			}
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data":     reversed_hist,
				"status":       1,
				"total_count":  total_count,
				"current_page": page_int,
			})

		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
				"status":   0,
			})
		}

	}
}

func ListImageHistoryV2(ctx *gin.Context) {
	if ctx.Request.Method == "GET" {
		ctx.HTML(http.StatusOK, "imageListV2.html", nil)
	} else {
		pwd := ctx.PostForm("password")
		count := ctx.PostForm("count")
		if audit.Auth(ctx, pwd, pwd == service.AuthPassword) {
			count_int, err := strconv.Atoi(count)
			if err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{
					"ret_data": nil,
					"status":   0,
				})
				return
			}
			hist := service.GetImageRecord(count_int)

			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": hist,
				"status":   1,
			})

		} else {
			fmt.Println("error")
			ctx.JSON(http.StatusOK, gin.H{
				"ret_data": nil,
				"status":   0,
			})
		}

	}
}
func ListImageHistoryQS(ctx *gin.Context) {
	if ctx.Request.Method == "GET" {

		hist := service.GetImageQSRecord()

		ctx.HTML(http.StatusOK, "gallery.html", hist)

	}
}

func ListHistorys(ctx *gin.Context) {
	hist := service.GetImageRecord(50)
	ctx.HTML(http.StatusOK, "images.html", gin.H{"history": hist})
}
