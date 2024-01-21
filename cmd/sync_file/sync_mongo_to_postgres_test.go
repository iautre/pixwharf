package sync_file

import (
	"context"
	"testing"

	"github.com/iautre/imgcloud/internal/pkg/repository"
)

func TestStart(t *testing.T) {
	rmongo := repository.NewFileRepository("mongo")
	res, err := rmongo.All(context.TODO())
	if err != nil {
		t.Log(err.Error())
	} else {
		t.Log(len(res))
	}
	rg := repository.NewFileRepository()
	for i, f := range res {
		err := rg.Save(context.TODO(), f)
		if err != nil {
			t.Log(err.Error())
			return
		}
		t.Logf("over%d", i)
	}
}

// func Main() {
// 	rmongo := repository.NewFileRepository("mongo")
// 	res, err := rmongo.All(context.TODO())
// 	log.Fatal(err.Error())
// 	log.Fatal(len(res))
// }
