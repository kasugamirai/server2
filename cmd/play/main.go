package main

import (
	"fmt"
	"os"
	"sort"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/mmcdole/gofeed"
)

func feed_from_url() {

	fp := gofeed.NewParser()
	feed, _ := fp.ParseURL("https://www.zhihu.com/rss")
	sort.Sort(feed)

	fmt.Println(feed.Title)
	fmt.Println(feed)
	for _, v := range feed.Items {
		fmt.Printf("title: %s, desc: %s\n", v.Title, v.Description)
		cvt := md.NewConverter("", true, nil)
		descMd, err := cvt.ConvertString(v.Description)
		if err != nil {
			fmt.Println(descMd)
		}
	}
}

func main() {
	if len(os.Args) > 1 {
		feed_from_url()
	}
}
