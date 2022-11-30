package action

import (
	"fmt"
	"github.com/chromedp/cdproto/network"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

const likeUrl = "https://learn.sugon.com/api/course/userscore/saveLike"
const commentUrl = "https://learn.sugon.com/api/course/comment/saveCourse"
const saveCourseScore = "https://learn.sugon.com/api/course/userscore/saveCourseScore" //课程评分
const videUrl = "https://learn.sugon.com/api/course/usercourseresource/online"
const sleepTime = 3

var log *zap.Logger

type ScoreInterface interface {
	Exec()
}
type Info struct {
	cookies []*network.Cookie
	token   string
}

func New(cookies []*network.Cookie) *Info {
	return &Info{
		cookies: cookies,
	}
}

func (i Info) Exec() {
	InitLogger()
	i.requestAndComment()
	i.seeVideo()
	time.Sleep(sleepTime * 100 * time.Second)
	i.seeVideo()
	time.Sleep(sleepTime * 2 * 100 * time.Second)
	i.seeVideo()
}

func (i Info) requestAndComment() {

	fmt.Println("===============like==============")
	var params = "{\"score\":1,\"thirdPartId\":\"1567842985496268801\",\"thirdPartName\":\"存储基础知识\",\"typeCode\":\"LIKE\"}"
	var token string
	var sb = new(strings.Builder)
	for index, cookie := range i.cookies {
		if strings.Compare(cookie.Name, "DP_Token") == 0 {
			token = cookie.Value
		}
		if index == len(i.cookies)-1 {
			sb.Write([]byte(cookie.Name + "=" + cookie.Value))
		} else {
			sb.Write([]byte(cookie.Name + "=" + cookie.Value + ";"))
		}
	}
	clientCook := &http.Cookie{Name: "cookie", Value: sb.String()}

	req, _ := http.NewRequest("POST", likeUrl, strings.NewReader(params))
	req.AddCookie(clientCook)
	if len(token) <= 0 {
		fmt.Println("token is empty")
		return
	}
	i.token = token
	client := &http.Client{
		Timeout: 6 * time.Second,
	}
	req.Header.Add("oatoken", token)
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Error("点赞失败", zap.Error(err))
		return
	}
	defer resp.Body.Close()
	b, _ := ioutil.ReadAll(resp.Body)
	fmt.Println(string(b))
	time.Sleep(sleepTime * time.Second)
	//==================comment=================
	fmt.Println("===============comment==============")
	var commentParas = "{\"thirdId\":\"1567842985496268801\",\"type\":\"FORUM\",\"commentId\":null,\"content\":\"666666\",\"anonymous\":1,\"firstCommentId\":null,\"replyObjectItcode\":null,\"replyObjectName\":null,\"replyObjectAvatar\":null,\"thirdPartName\":\"存储基础知识\"}"
	req2, err := http.NewRequest("POST", commentUrl, strings.NewReader(commentParas))
	req2.AddCookie(clientCook)
	req2.Header.Add("oatoken", token)
	req2.Header.Add("Content-Type", "application/json")
	resp2, err := client.Do(req2)
	if err != nil {
		log.Error("评论失败", zap.Error(err))
		return
	}
	defer resp2.Body.Close()
	b2, _ := ioutil.ReadAll(resp2.Body)
	fmt.Println(string(b2))
	time.Sleep(sleepTime * time.Second)
	//================ score=================
	/*fmt.Println("===============score==============")
	var scoreParams = "{\"score\":4,\"thirdPartId\":\"1590302566960824321\",\"thirdPartName\":\"项目竞争过程管理\",\"typeCode\":\"COURSE\"}"
	req3, err := http.NewRequest("POST", saveCourseScore, strings.NewReader(scoreParams))
	req3.AddCookie(clientCook)
	req3.Header.Add("oatoken", token)
	req3.Header.Add("Content-Type", "application/json")
	resp3, err := client.Do(req3)
	if err != nil {
		log.Error("点赞失败", zap.Error(err))
		return
	}
	defer resp3.Body.Close()
	b3, _ := ioutil.ReadAll(resp3.Body)
	fmt.Println(string(b3))
	time.Sleep(sleepTime)*/

}

func (i Info) seeVideo() {
	var params = "{\"courseId\":\"1575034187320528897\",\"courseResourceId\":\"1575034439230427138\",\"studyTime\":600,\"type\":0,\"state\":1,\"itemStudyTime\":600,\"resourceTime\":\"3905\"}"
	var token string
	var sb = new(strings.Builder)
	for index, cookie := range i.cookies {
		if strings.Compare(cookie.Name, "DP_Token") == 0 {
			token = cookie.Value
		}
		if index == len(i.cookies)-1 {
			sb.Write([]byte(cookie.Name + "=" + cookie.Value))
		} else {
			sb.Write([]byte(cookie.Name + "=" + cookie.Value + ";"))
		}
	}
	clientCook := &http.Cookie{Name: "cookie", Value: sb.String()}

	req, _ := http.NewRequest("POST", videUrl, strings.NewReader(params))
	req.AddCookie(clientCook)
	if len(token) <= 0 {
		fmt.Println("token is empty")
		return
	}
	i.token = token
	client := &http.Client{Timeout: 6 * time.Second}
	req.Header.Add("oatoken", token)
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Error("看视频失败", zap.Error(err))
		return
	}
	defer resp.Body.Close()
	b, _ := ioutil.ReadAll(resp.Body)
	fmt.Println(string(b))
	time.Sleep(sleepTime * time.Second)
	fmt.Println("===================finished video==================")
}
func InitLogger() {
	log, _ = zap.NewProduction()
}
