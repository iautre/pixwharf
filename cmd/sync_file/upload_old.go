package sync_file

// func UploadOld() {
// 	//获取文章
// 	mms := selectAll()
// 	i := 0
// 	for _, mm := range mms {
// 		title := mm["title"].(string)
// 		//上传文件
// 		url := upload(title, mm["path"].(string), mm["mime"].(string), mm["size"].(int64), mm["cid"].(int64), mm["created"].(int64))
// 		fmt.Printf("%s \n", url)
// 		update("https://p1.static.example.com/uploads"+mm["path"].(string), url)
// 		i = i + 1
// 		fmt.Printf("第 %d 个", i)
// 	}
// 	//获取图片地址

// 	//更新地址

// 	fmt.Printf("over %d", i)
// }

// func selectAll() []map[string]any {
// 	mm := make([]map[string]any, 0)

// 	mm = append(mm, map[string]any{
// 		"title":   "cover2",
// 		"path":    "/postcard/img/cover2.jpg",
// 		"mime":    "image/jpg",
// 		"size":    int64(1),
// 		"cid":     int64(4),
// 		"created": time.Date(2017, 8, 1, 22, 0, 0, 0, time.Local).Unix(),
// 	})
// 	return mm
// }
// func selectAll2() []map[string]any {
// 	mm := make([]map[string]any, 0)
// 	gowk.Mysql().Table("metype_contents").Where("type = ?", "attachment").Find(&mm)
// 	return mm
// }

// func upload(title, path, mime string, size int64, cid int64, times int64) string {
// 	fmt.Printf("%s %s %s %d %d %d \n", title, path, mime, size, cid, times)
// 	// if 1 == 1 {
// 	// 	return ""
// 	// }
// 	ttt := gowk.Time{Time: time.Unix(times, 0)}
// 	fileModel := model.NewFile(mime, title, size, ttt, "example.com")
// 	s := service.NewService()
// 	fs := s.GetFileSystem()
// 	file, err := os.OpenFile("/home/dev/app/coding/imgcloud/usr"+path, os.O_RDONLY, 0)
// 	if err != nil {
// 		fmt.Println(err)
// 		panic(err)
// 	}
// 	defer file.Close()
// 	ha := sha256.New()
// 	if _, err := io.Copy(ha, file); err != nil {
// 		log.Error(context.TODO(), err)
// 		gowk.Panic(gowk.ERR, err.Error())
// 	}
// 	ff, err := file.Stat()
// 	if err != nil {
// 		log.Error(context.TODO(), err)
// 		gowk.Panic(gowk.ERR, err.Error())
// 	}
// 	fileModel.Size = ff.Size()
// 	fileModel.Sha256 = hex.EncodeToString(ha.Sum(nil))
// 	file, err = os.OpenFile("/home/dev/app/coding/imgcloud/usr"+path, os.O_RDONLY, 0)
// 	if err != nil {
// 		fmt.Println(err)
// 		panic(err)
// 	}
// 	err = fs.Put(context.TODO(), fileModel, file)
// 	if err != nil {
// 		log.Error(context.TODO(), err)
// 		gowk.Panic(gowk.ERR, err.Error())
// 	}

// 	// 入库
// 	err = fileModel.Add(context.TODO())
// 	if err != nil {
// 		log.Error(context.TODO(), err)
// 		gowk.Panic(gowk.ERR, err.Error())
// 	}
// 	outside := &model.Outside{
// 		FileKey: fileModel.Key,
// 		AppKey:  "63441abfb942f2e43426ea23",
// 		BizName: "content",
// 		BizKey:  fmt.Sprintf("%v", cid),
// 	}
// 	outside.Add(context.TODO())
// 	return fmt.Sprintf("https://p1.example.net/%s/1", fileModel.Id.Hex())
// }

// func update(path, url string) {
// 	fmt.Printf("%s>>%s \n", path, url)
// 	// context_path := "https://example.com" + path
// 	// fmt.Printf("%s \n", context_path)
// 	// gowk.Mysql().Table("content").Exec("update content set content = REPLACE(content, ?, ?)", path, url)
// 	// gowk.Mysql().Table("metype_contents").Exec("update metype_contents set text = REPLACE(text, ?, ?) where type = 'attachment'", path, url)
// }
