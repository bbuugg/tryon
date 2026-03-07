package passport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"server/utility/api"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/oauth2"
)

type UserInfo struct {
	Uuid            string
	Name            string
	Nickname        string
	Gender          uint8
	Email           string
	EmailVerifiedAt time.Time
	Avatar          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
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
	// todo 处理接口请求失败的报错
	req, _ := http.NewRequest(http.MethodGet, getRedirectURL()+"/oauth/user/info", nil)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", "Bearer "+token.AccessToken)
	res, err := http.DefaultClient.Do(req)
	defer res.Body.Close()
	if err != nil {
		return nil, err
	}
	data, _ := io.ReadAll(res.Body)
	var response api.Response[*UserInfo]
	json.Unmarshal(data, &response)

	return response.Data, err
}

func Logout(redirectURI string) string {
	return getRedirectURL() + "/logout?redirect_uri=" + redirectURI
}

func UserCenter(redirectURI string) string {
	return getRedirectURL() + "/user/center?redirect_uri=" + redirectURI
}
