package main

import (
	"ailearn/action"
	"context"
	"encoding/json"
	"fmt"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

var log *zap.Logger
var classUrl = "https://learn.sugon.com/curriculum/subject?id=1567842985496268801&resourceCatalog=0"

var info action.Info

func main() {
	InitLogger()
	fmt.Println("=============my step begin=============")
	chromeOpsInit()

}

func chromeOpsInit() {
	//建立上下文
	ctx, _ := context.WithCancel(context.Background())
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("restore-on-startup", false),
		chromedp.Flag("new-window", true),
		chromedp.Flag("start-maximized", true),
	)

	allocCtx, _ := chromedp.NewExecAllocator(ctx, opts...)
	context, _ := chromedp.NewContext(allocCtx)
	//context, _ := chromedp.NewContext(allocCtx, chromedp.WithDebugf(olog.Printf))
	if err := chromedp.Run(context, chromedp.Navigate("")); err != nil {
		log.Info("my god", zap.Error(err))
	}
	if err := chromedp.Run(context, inputPassword()); err != nil {
		log.Info("my god", zap.Error(err))
	}
	var scoreAction action.ScoreInterface = info
	scoreAction.Exec()

	/*if err := chromedp.Run(context, chromedp.Navigate(classUrl)); err != nil {
		log.Info("my god", zap.Error(err))
	}*/
	// defer cancel()

}

func inputPassword() chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.WaitVisible(`Username`, chromedp.ByID),
		chromedp.SendKeys(`Username`, "", chromedp.ByID),
		chromedp.SendKeys(`Password`, "", chromedp.ByID),
		chromedp.WaitVisible(`//input[@value="登录"]`, chromedp.BySearch),
		chromedp.Click(`//input[@value="登录"]`, chromedp.BySearch),
		chromedp.WaitVisible(`//img[@alt="学习平台"]`, chromedp.BySearch),
		chromedp.ActionFunc(func(ctx context.Context) error {
			cookies, err := network.GetAllCookies().Do(ctx)
			info = *action.New(cookies)
			jsonstr, err := json.Marshal(cookies)
			log.Info(string(jsonstr))
			if err != nil {
				return err
			}
			return nil
		}),
	}
}

func InitLogger() {
	log, _ = zap.NewProduction()
}
