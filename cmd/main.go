package main

import (
	"cloudws/api"
	"cloudws/server"
)

func main() {
	s := server.New()
	s.POST("/file/upload", api.UploadFile)
	s.GET("/file/uploadHeader", api.UploadFileHeader)
	s.Spin()
}
