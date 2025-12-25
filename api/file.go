package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// UploadFile 处理文件上传
func UploadFile(w http.ResponseWriter, r *http.Request) {
	// 限制上传文件大小为 32MB
	r.ParseMultipartForm(32 << 20)

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 创建uploads目录（如果不存在）
	uploadDir := "./uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, 0755)
	}

	// 创建目标文件
	dst, err := os.Create(filepath.Join(uploadDir, handler.Filename))
	if err != nil {
		http.Error(w, "Error creating the file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// 复制文件内容
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message": "File uploaded successfully", "filename": "%s"}`, handler.Filename)
}

// UploadFileHeader 返回文件上传的表单页面
func UploadFileHeader(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>QUIC File Upload</title>
</head>
<body>
    <h1>QUIC HTTP/3 File Upload</h1>
    <form enctype="multipart/form-data" action="/file/upload" method="post">
        <input type="file" name="file" />
        <input type="submit" value="Upload" />
    </form>
</body>
</html>`
	fmt.Fprint(w, html)
}
