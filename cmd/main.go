package main

import (
	"ailearn/action"
	"context"
	"encoding/json"
	"fmt"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"math/rand"
	"os"
	"time"
)

var log *zap.Logger
var classUrl = "https://learn.sugon.com/curriculum/subject?id=1567842985496268801&resourceCatalog=0"

var info action.Info

type config struct {
	Url  string `yaml:"url,omitempty"`
	Name string `yaml:"user,omitempty"`
	Key  string `yaml:"special,omitempty"`
}

var configuration config

func main() {
	InitLogger()
	//init configuration
	fmt.Println(os.UserHomeDir())
	file, err := ioutil.ReadFile("config.yml")
	if err != nil {
		log.Error("configuration read failed!!", zap.Error(err))
		return
	}
	var conf config
	err3 := yaml.Unmarshal(file, &conf)
	if err3 != nil {
		log.Error("yaml parse failed!!", zap.Error(err))
	}
	configuration = conf

	rand.Seed(time.Now().UnixNano())
	num := rand.Intn(100)

	fmt.Println(configuration.Url)

	fmt.Println("=============my step begin=============", num)
	time.Sleep(time.Second * time.Duration(num))
	chromeOpsInit()
	os.Exit(0)

}

func chromeOpsInit() {
	//建立上下文
	ctx, _ := context.WithCancel(context.Background())
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("restore-on-startup", false),
		chromedp.Flag("new-window", true),
		chromedp.Flag("start-maximized", true),
	)

	allocCtx, _ := chromedp.NewExecAllocator(ctx, opts...)
	context, cancel := chromedp.NewContext(allocCtx)
	//context, _ := chromedp.NewContext(allocCtx, chromedp.WithDebugf(olog.Printf))
	if err := chromedp.Run(context, chromedp.Navigate(configuration.Url)); err != nil {
		log.Info("my god", zap.Error(err))
	}
	if err := chromedp.Run(context, inputPassword()); err != nil {
		log.Info("my god", zap.Error(err))
	}
	var scoreAction action.ScoreInterface = info
	scoreAction.Exec()

	if err := chromedp.Run(context, chromedp.Navigate(classUrl)); err != nil {
		log.Info("my god", zap.Error(err))
	}
	defer cancel()

}

func inputPassword() chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.WaitVisible(`app`, chromedp.ByID),
		chromedp.SendKeys(`#app > div.hello > form > div:nth-child(1) > div > div > input`, configuration.Name, chromedp.ByQuery),
		chromedp.SendKeys(`#app > div.hello > form > div:nth-child(2) > div > div > input`, configuration.Key, chromedp.ByQuery),
		chromedp.Click(`#app > div.hello > form > div:nth-child(3) > div > button`, chromedp.ByQuery),
		chromedp.WaitVisible("#bigindex_bigbox > div.bigindex_last > div > div:nth-child(4) > img", chromedp.ByQuery),
		chromedp.ActionFunc(func(ctx context.Context) error {

			var localStorage string
			result := chromedp.Evaluate(`sessionStorage.getItem('token')`, &localStorage)
			result.Do(ctx)
			//chromedp.Evaluate("sessionStorage.getItem('token')", &res)
			cookies := make([]*network.Cookie, 0)
			cc := network.Cookie{
				Name:  "DP_Token",
				Value: localStorage,
			}
			cookies = append(cookies, &cc)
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
