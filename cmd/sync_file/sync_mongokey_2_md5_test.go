package sync_file

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

func TestSync(t *testing.T) {
	//获取所有文件
	repository := repository.NewFileRepository()
	files, err := repository.All(context.TODO())
	if err == nil {
		var i = 0
		var fs service.FileService
		for _, file := range files {
			if file.Md5 != file.Key && strings.Contains(file.Path, file.Key) && !strings.Contains(file.Path, file.Md5) {
				i = i + 1
				old_path := file.Path
				new_path := strings.Replace(file.Path, file.Key, file.Md5, -1)
				handler, _ := fs.GetFileSystemById(context.TODO(), file.DriverId)
				fmt.Println(i)
				// fmt.Println(old_path)
				// fmt.Println(new_path)
				// continue

				err := handler.Move(context.TODO(), old_path, new_path)
				if err != nil {
					fmt.Println(old_path)
					fmt.Println(new_path)
					fmt.Println(err.Error())
					fmt.Println("#################### no ")
					continue
				}
				file.Path = new_path
				err = repository.Save(context.TODO(), file)
				if err != nil {
					fmt.Println(old_path)
					fmt.Println(new_path)
					fmt.Println(err.Error())
					fmt.Println("#################### no ")
					continue
				}
				fmt.Println("#################### ok ")
				// return
			}
		}
	}
}
