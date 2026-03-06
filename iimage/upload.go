package iimage

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"mime"
	"os"
	"path"
)

func UploadImage(img image.Image, imgType, imgName string) (error, string) {
	var err            error
	var imgFile        *os.File
	var imageExtension []string
	if imageExtension, err = mime.ExtensionsByType(imgType); err != nil {
		return err, ""
	}
	// TODO: Prevent overwriting existing images
	if imgFile, err = os.OpenFile(path.Join("public", imgName + imageExtension[0]), os.O_WRONLY | os.O_CREATE, 0644); err != nil {
		return err, ""
	}
	switch(imgType) {
	case "image/png":
		err = png.Encode(imgFile, img)
	case "image/gif":
		err = gif.Encode(imgFile, img, nil)
	case "image/jpeg":
		err = jpeg.Encode(imgFile, img, nil)
	default:
		err = fmt.Errorf("unknown filetype: %s", imgType)
	}
	imgFile.Close()
	return err, imgName + imageExtension[0]
}
