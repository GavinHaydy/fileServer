package main

import (
	"fmt"
	"gavinFileServer/conf"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	conf.MustInitConfByEnv()

	r := gin.Default()

	// 确保上传目录存在
	uploadDir := "./file"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		panic(err)
	}

	// 提供静态目录服务
	// 上传后的文件可以通过 http://localhost:20004/files/<filename> 访问
	r.Static("/files", uploadDir)

	// 上传接口
	r.POST("/file/v1/api/upload", func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil {
			//c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.JSON(http.StatusBadRequest, gin.H{
				"code": http.StatusBadRequest,
				"et":   "fail",
				"em":   err.Error(),
				"data": struct{}{},
			})
			return
		}

		files := form.File["file"]
		if len(files) > 5 {
			//c.JSON(http.StatusBadRequest, gin.H{"error": "最多支持 5 个文件"})
			c.JSON(http.StatusBadRequest, gin.H{
				"code": http.StatusBadRequest,
				"et":   "fail",
				"em":   "files > 5 ",
				"data": struct{}{},
			})
			return
		}

		//var uploaded []gin.H
		var uploaded []interface{}

		for _, file := range files {
			if file.Size > 10*1024*1024 {
				//c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("文件 %s 超过 10MB", file.Filename)})
				c.JSON(http.StatusBadRequest, gin.H{
					"code": http.StatusBadRequest,
					"et":   "fail",
					"em":   "file too large",
					"data": struct{}{},
				})
				return
			}
			//fmt.Println(file)

			ext := filepath.Ext(file.Filename)
			newName := uuid.New().String() + ext
			dst := filepath.Join(uploadDir, newName)

			if err := c.SaveUploadedFile(file, dst); err != nil {
				//c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				c.JSON(http.StatusInternalServerError, gin.H{
					"code": http.StatusInternalServerError,
					"et":   "fail",
					"em":   err.Error(),
					"data": interface{}(uploaded),
				})
				return
			}

			uploaded = append(uploaded, gin.H{
				"fieldname":    file.Filename,
				"originalname": file.Filename,
				"filename":     newName,
				"size":         file.Size,
				"url":          fmt.Sprintf("%s:%s/files/%s", conf.Conf.Files.Host, conf.Conf.Files.Port, newName),
			})
		}

		//c.JSON(http.StatusOK, gin.H{"files": uploaded})
		c.JSON(http.StatusOK, gin.H{
			"code": http.StatusOK,
			"et":   "success",
			"em":   "success",
			"data": interface{}(uploaded),
		})
	})

	r.Run(":58888") // 启动在 20004 端口
}
