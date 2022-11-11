package action

import (
	"fmt"
	"github.com/chromedp/cdproto/network"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	"strings"
)

const likeUrl = "https://learn.asu2gon.com/api/course/userscore/saveLike"
const commentUrl = "https://learn.asu2gon.com/api/course/comment/saveCourse"
const saveCourseScore = "https://learn.asu2gon.com/api/course/userscore/saveCourseScore" //课程评分
var log *zap.Logger

type ScoreInterface interface {
	Exec()
}
type Info struct {
	cookies []*network.Cookie
}

func New(cookies []*network.Cookie) *Info {
	return &Info{
		cookies: cookies,
	}
}

func (i Info) Exec() {
	InitLogger()
	i.requestAndComment()
}

func (i Info) requestAndComment() {

	fmt.Println("===============like==============")
	var params = "{\"score\":1,\"thirdPartId\":\"1567842985496268801\",\"thirdPartName\":\"存储基础知识\",\"typeCode\":\"LIKE\"}"
	var token string
	var sb = new(strings.Builder)
	for _, cookie := range i.cookies {
		if strings.Compare(cookie.Name, "DP_Token") == 0 {
			token = cookie.Value
		}
		sb.Write([]byte(cookie.Name + "=" + cookie.Value + "; "))
	}
	clientCook := &http.Cookie{Name: "cookie", Value: sb.String()}

	req, _ := http.NewRequest("POST", likeUrl, strings.NewReader(params))
	req.AddCookie(clientCook)
	if len(token) <= 0 {
		fmt.Println("token is empty")
		return
	}
	client := &http.Client{}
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
	//================ score=================
	fmt.Println("===============score==============")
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

}
func InitLogger() {
	log, _ = zap.NewProduction()
}
