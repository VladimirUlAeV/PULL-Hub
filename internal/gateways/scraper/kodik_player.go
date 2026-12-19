package scraper

import (
	//	"Hub/internal/gateways"
	"Hub/internal/entities"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Kodik struct{
	Client *http.Client
}

func NewKodik(c *http.Client) *Kodik{
	return &Kodik{
		Client: c,
	}
}

type uRLParams struct{
	D string `json:"d"`
	D_sign string `json:"d_sign"`
	PD string `json:"pd"`
	PD_sign  string `json:"pd_sign"`
	Ref string `json:"ref"`
	Ref_sign string `json:"ref_sign"`

} 

type links struct{
	Links map[string][]struct{
	Src  string `json:"src"`
	Type string `json:"type"`
	} `json:"links"`
}

func decodeKodikLink(encoded string) (string, error) {
	shifted := make([]byte, len(encoded))
	for i := 0; i < len(encoded); i++ {
		c := encoded[i]
		switch {
		case c >= 'a' && c <= 'z':
			shifted[i] = 'a' + (c-'a'+18)%26
		case c >= 'A' && c <= 'Z':
			shifted[i] = 'A' + (c-'A'+18)%26
		default:
			shifted[i] = c
		}
	}

	clean := strings.TrimRight(string(shifted), "=")
	decoded, err := base64.RawStdEncoding.DecodeString(clean)
	if err != nil {
		return "", err
	}

	link := string(decoded)
	if strings.HasPrefix(link, "//") {
		link = "https:" + link
	}

	return link, nil
}

func (k *Kodik)VideoThread(ctx context.Context, name, Url, refer string, meta map[string]string) (string, error){
	if name != "kodik"{
		return "", entities.ErrNotSupport
	}

	if !strings.HasPrefix(Url, "https://kodikplayer.com/seria"){
		voice, ok := meta["voice"]
		if !ok{
			return "", nil
		}
		kodiktrueurl, err := k.AnimeGoforKodik(ctx, k.Client, Url, refer, voice)
		if err != nil{
			return "", err
		}
		Url = kodiktrueurl
	}
	
	c := k.Client
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, Url, nil)
	if err != nil{
		return "", nil
	}

	r.Header.Set("accept","text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	r.Header.Set("accept-language","ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	r.Header.Set("referer", refer)
	r.Header.Set("sec-ch-ua", `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"`)
	r.Header.Set("user-agent","Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	res, err := c.Do(r)
	if err != nil{
		return "", err
	}
	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil{
		return "", err
	}
	JsData:= doc.Find(`script[type="text/javascript"]`).First().Text()
	_, after, found := strings.Cut(JsData, "var urlParams = '")
	rawJSON, _, found := strings.Cut(after, "';")
	if !found {
    	return "", nil
	}
	var Data uRLParams
	if err := json.Unmarshal([]byte(rawJSON),&Data); err != nil{
		return "", err
	}
	parts := strings.Split(Url, "/")
	if len(parts) < 6{
		return "", nil
	}
	mediaType := parts[3]
	id := parts[4]
	hash := parts[5]
	ref, err := url.QueryUnescape(Data.Ref) //защита от двойного декодирования
	if err != nil {
		return "", err
	}
	//параметры тела запроса
	form := url.Values{}
	form.Set("d", Data.D)
	form.Set("d_sign", Data.D_sign)
	form.Set("pd", Data.PD)
	form.Set("pd_sign", Data.PD_sign)
	form.Set("ref", ref)
	form.Set("ref_sign", Data.Ref_sign)
	form.Set("type", mediaType)
	form.Set("id", id)
	form.Set("hash", hash)
	form.Set("bad_user", "false")
	form.Set("cdn_is_working", "true")
	form.Set("info", "{}")

	body := strings.NewReader(form.Encode())

	rFtor, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://kodikplayer.com/ftor", body)
	if err != nil {
		return "", err
	}

	rFtor.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	rFtor.Header.Set("Origin", "https://kodikplayer.com")
	rFtor.Header.Set("Referer", Url)
	rFtor.Header.Set("X-Requested-With", "XMLHttpRequest")
	rFtor.Header.Set("user-agent","Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	resFtor, err := c.Do(rFtor)
	if err != nil{
		return "", err
	}
	if resFtor.StatusCode != http.StatusOK{
		return "", nil
	}
	bodyFtor, err := io.ReadAll(resFtor.Body)
	if err != nil{
		return "", err
	}
	resFtor.Body.Close()
	var Link links
	var M3u8 string
	if err := json.Unmarshal(bodyFtor, &Link); err != nil{
		return "", err
	}
	if streams, ok := Link.Links["720"]; ok && len(streams) > 0 {
		encodedSrc := streams[0].Src
		M3u8, err = decodeKodikLink(encodedSrc)
		if err != nil{
			return "", err
		}
	}

	return M3u8, nil
}