package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/imroc/req/v3"

	//! 导入 goquery
	"github.com/PuerkitoBio/goquery"
)

type Menu struct {
	Title string
	Url   string
}

func main() {

	allmenu := getAllMenu()
	for _, menu := range allmenu {
		fmt.Println(menu.Title, menu.Url)
		client := req.C() // 创建一个客户端实例
		request := client.R()
		resp, err := request.Get(menu.Url)
		if err != nil {
			log.Println("Error:", err)
			return
		}
		//log.Println("Response:", resp.String())
		doc, _ := goquery.NewDocumentFromReader(resp.Body)
		//!todo  找到<div class="content"><p>的内容
		var pchapterContent []string
		doc.Find("div.content p").Each(func(j int, p *goquery.Selection) {
			text := p.Text()
			pchapterContent = append(pchapterContent, text)
		})
		filepath := "static/" + menu.Title + ".md"
		f, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Println("Error:", err)
			return
		}
		defer f.Close()
		if _, err := f.WriteString("# " + menu.Title + "\n\n"); err != nil {
			log.Println("Error:", err)
			return
		}
		if _, err := f.WriteString("```text\n"); err != nil {
			log.Println("Error:", err)
			return
		}

		for _, content := range pchapterContent {
			if _, err := f.WriteString(content + "\n\n"); err != nil {
				log.Println("Error:", err)
				return
			}
		}

		if _, err := f.WriteString("```\n\n"); err != nil {
			log.Println("Error:", err)
			return
		}

		// 只打印第一个章节内容
		//break
	}

}

func getAllMenu() []Menu {
	var allMenu []Menu
	for i := int64(1); i <= 13; i++ {
		menu := getMenu(i)
		allMenu = append(allMenu, menu...)
	}
	//fmt.Println("Total chapters:", len(allMenu))
	log.Println(allMenu)
	return allMenu
}

func getMenu(page int64) []Menu {
	client := req.C()     // 创建一个客户端实例
	request := client.R() // 创建一个请求实例
	resp, err := request.Get("https://m.ilwxs.com/shu/82074_" + strconv.FormatInt(page, 10))
	if err != nil {
		log.Println("Error:", err)
		return nil
	}
	//log.Println("Response:", resp.String())

	//!

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Println("Error:", err)
		return nil
	}
	//fmt.Println(doc.Html())

	//! 找到 class 为read 的ul 标签

	var menu []Menu
	doc.Find("ul.read").Each(func(i int, s *goquery.Selection) {
		//! 如果存在 class 为read 的ul 标签
		s.Find("li").Each(func(j int, li *goquery.Selection) {
			//! 遍历 ul 标签下的所有 li 标签
			a := li.Find("a") // 找到 li 标签下的 a 标签
			href, exists := a.Attr("href")
			if exists {
				//! 如果存在 href 属性
				title := a.Text() // 获取 a 标签的文本内容
				newbaseUrl := "https://m.ilwxs.com" + href
				//fmt.Printf("Chapter %d: %s - %s\n", j+1, title, newbaseUrl)
				menu = append(menu, Menu{Title: title, Url: newbaseUrl})
			}
		})
	})

	return menu

}
