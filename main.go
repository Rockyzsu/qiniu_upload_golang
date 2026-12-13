/*
 * #Date: 2021-11-22 21:58:08
 * #Author: Rocky Chen
 * #LastEditors: Rocky Chen
 * #LastEditTime: 2021-11-23 01:29:20
 * #FilePath: \qiniu_web_gin\main.go
 * #Description: 七牛上传图片
 */

package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"io"
	"log"
	"net/http"
	"os"
	"qiniu/router"
	"qiniu/service"
	"time"
)

func main() {
	if err := os.MkdirAll("log", 0700); err != nil {
		log.Fatal(err)
	}
	auditFile, err := os.OpenFile("log/audit.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		log.Fatal(err)
	}
	defer auditFile.Close()
	gin.DefaultWriter = io.MultiWriter(os.Stdout, auditFile)
	routerObj := router.Router()
	srv := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", service.Port),
		Handler:           routerObj,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       10 * time.Minute,
		WriteTimeout:      10 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}
	log.Fatalln(srv.ListenAndServe())
}
