package internal

type FileData struct {
    Filename string
    FileType string
    FileSize int64
}

func NewFileData(filename string, filetype string, filesize int64) *FileData {
    return &FileData{
        Filename: filename,
        FileType: filetype,
        FileSize: filesize,
    }
}