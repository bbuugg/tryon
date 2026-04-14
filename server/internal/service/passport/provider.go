package passport

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/oauth2"
)

// UserInfo holds the user profile returned by the passport OAuth server.
type UserInfo struct {
	Uuid            string    `json:"uuid"`
	Name            string    `json:"name"`
	Nickname        string    `json:"nickname"`
	Gender          uint8     `json:"gender"`
	Email           string    `json:"email"`
	EmailVerifiedAt time.Time `json:"email_verified_at"`
	Avatar          string    `json:"avatar"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// passportAPIResponse is the standard envelope returned by the passport service.
type passportAPIResponse struct {
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Data    *UserInfo `json:"data"`
}

var config *oauth2.Config

func getRedirectURL() string {
	baseURL, _ := g.Cfg().Get(context.Background(), "passport.baseURL")
	return baseURL.String()
}

func oauthConfig() *oauth2.Config {
	if config == nil {
		clientId, _ := g.Cfg().Get(context.Background(), "passport.clientId")
		clientSecret, _ := g.Cfg().Get(context.Background(), "passport.clientSecret")
		redirectURL, _ := g.Cfg().Get(context.Background(), "passport.redirectURL")
		config = &oauth2.Config{
			ClientID:     clientId.String(),
			ClientSecret: clientSecret.String(),
			Scopes:       []string{"base_info"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  getRedirectURL() + "/oauth/authorize",
				TokenURL: getRedirectURL() + "/oauth/token",
			},
			RedirectURL: redirectURL.String(),
		}
	}

	return config
}

func Redirect(state string) string {
	return oauthConfig().AuthCodeURL(state, oauth2.AccessTypeOnline)
}

func Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return oauthConfig().Exchange(ctx, code)
}

func GetUserInfo(token *oauth2.Token) (*UserInfo, error) {
	req, err := http.NewRequest(http.MethodGet, getRedirectURL()+"/oauth/user/info", nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", "Bearer "+token.AccessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求用户信息失败: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("passport 返回非 200 状态码: %d", res.StatusCode)
	}
	data, _ := io.ReadAll(res.Body)
	var response passportAPIResponse
	if err = json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %w", err)
	}
	return response.Data, nil
}

func Logout(redirectURI string) string {
	return getRedirectURL() + "/logout?redirect_uri=" + redirectURI
}

func UserCenter(redirectURI string) string {
	return getRedirectURL() + "/user/center?redirect_uri=" + redirectURI
}
