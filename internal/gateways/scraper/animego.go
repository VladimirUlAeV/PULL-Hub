package scraper // Скрапер - это программа или скрипт для автоматического сбора (парсинга) данных с веб-сайтов.

import (
	"Hub/internal/entities"
	"Hub/internal/gateways"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

type ScraperAnimeGo struct {
	client *http.Client
}
type animeLDJSON struct{
	Name string `json:"name"`
	AlterName string `json:"alternateName"`
	Image string `json:"image"`
	Path string
}
type jsonRes struct {
	Status string `json:"status"`
	Data   struct {
		Content string `json:"content"`
	} `json:"data"`
}

type episodePage struct {
	FirstNumber int `json:"firstNumber"`
}

func NewScraperAnimeGo(c * gateways.Client) *ScraperAnimeGo{
	return &ScraperAnimeGo{
		client: c.Client,
	}
}

func animeContentUrl (url string, c *http.Client, ctx context.Context)(*animeLDJSON, error){
	r, err := gateways.NewBasicRequst(ctx, url)
	if err != nil {
		return nil, err
	}

	res, err := c.Do(r)
	if err != nil {
		return nil, fmt.Errorf("animecontent get %s: %w: %w", url, gateways.ErrNetwork, err)
	}

	body := res.Body
	defer res.Body.Close()
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil{
		return nil, fmt.Errorf("animecontent get %s: %w: %w", url, gateways.ErrSiteParse, err)
	}
	
	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("animecontent get %s: %w", url, gateways.ErrNotFound)
		}
		return nil, fmt.Errorf("animecontent get %s: %w: %d", url, entities.ErrUnknown, res.StatusCode)
	}

	playerPath, ok := doc.Find(`div[data-anime-player-loader-url-value]`).Attr("data-anime-player-loader-url-value")
	if !ok || strings.TrimSpace(playerPath) == "" {
		return nil, fmt.Errorf("animecontent get %s: %w", url, gateways.ErrNotVideo)
	} 
	rawLDJson := strings.TrimSpace(doc.Find(`script[type="application/ld+json"]`).First().Text())
	if rawLDJson == "" {
		return nil, fmt.Errorf("animecontent get %s: %w: %w", url, gateways.ErrSiteParse, gateways.ErrNotFoundMetaData)
	}
	var meta animeLDJSON
	if err := json.Unmarshal([]byte(rawLDJson), &meta); err != nil {
		return nil, fmt.Errorf("animecontent get %s: %w: %w", url, entities.ErrUnknown, err)
	}
	meta.Path = res.Request.URL.Scheme + "://" + res.Request.URL.Host + playerPath
	return &meta, nil
}

func parseEpisodes(doc *goquery.Document, episodesIDs map[int]string){
	doc.Find(`div[data-anime-player-episodes-target="episode"]`).Each(func(_ int, s *goquery.Selection) {
		numStr, ok := s.Attr("data-episode-number")
		if !ok {
			return
		}

		epID, ok := s.Attr("data-episode")
		if !ok || epID == "" {
			return
		}

		epNum, err := strconv.Atoi(numStr)
		if err != nil {
			return
		}

		episodesIDs[epNum] = epID
	})
}

func fetchPlayerDoc(ctx context.Context, c * http.Client, url, refer string)(*goquery.Document, string, error){
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %w", url, entities.ErrUnknown, err)
	}
	r.Header.Set("Accept", "application/json")
	r.Header.Set("accept-language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	r.Header.Set("referer", refer)
	r.Header.Set("sec-ch-ua", `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"`)
	r.Header.Set("sec-fetch-site", "same-origin")
	r.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")
	r.Header.Set("x-requested-with", "XMLHttpRequest")
	r.Header.Set("sec-fetch-mode", "cors")
	r.Header.Set("sec-fetch-dest", "empty")
	r.Header.Set("sec-ch-ua-mobile", "?0")
	r.Header.Set("priority", "u=1, i")
	r.Header.Set("sec-ch-ua-platform", "Windows")
	
	res, err := c.Do(r)
	if err != nil {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %w", url, gateways.ErrNetwork, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %d", url, gateways.ErrNetwork, res.StatusCode)
	}
	baseURL := res.Request.URL.Scheme + "://" + res.Request.URL.Host
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %w", url, entities.ErrUnknown, err)
	} 

	var jsonRes jsonRes
	if err := json.Unmarshal(body, &jsonRes); err != nil {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %w", url, gateways.ErrSiteParse, err)
	} 
	if jsonRes.Status != "success" || strings.TrimSpace(jsonRes.Data.Content) == ""{
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w", url, gateways.ErrNotVideo)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(jsonRes.Data.Content))
	if err != nil {
		return nil, "", fmt.Errorf("fetchplayerdoc get %s: %w: %w", url, gateways.ErrSiteParse, err)
	}

	return doc, baseURL, nil
}

func parsePage(ctx context.Context, url, refer string, c *http.Client, episodesIDs map[int]string)error{
	doc, _, err := fetchPlayerDoc(ctx, c, url, refer)
	if err != nil{
		return err
	}
	parseEpisodes(doc, episodesIDs)
	return nil
}

func getCvhPlaylistURL(ctx context.Context, c *http.Client, cvhIframeURL, refer string) (string, error) {
	r, err := gateways.NewBasicRequst(ctx, cvhIframeURL)
	if err != nil {
		return "", err
	}
	r.Header.Set("referer", refer)
	

	res, err := c.Do(r)
	if err != nil {
		return "", fmt.Errorf("getCvhPlaylistURL get %s: %w: %w", refer, gateways.ErrNetwork, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("getCvhPlaylistURL get %s: %w: %d", refer, gateways.ErrNetwork, res.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return "", fmt.Errorf("getCvhPlaylistURL get %s: %w: %w", refer, gateways.ErrSiteParse, err)
	}

	vp := doc.Find("video-player#pcvh").First()
	titleID, okID := vp.Attr("data-title-id")
	pubID, okPub := vp.Attr("data-publisher-id")
	aggr, okAggr := vp.Attr("data-aggregator")
	if !okID || !okPub || !okAggr {
		return "", fmt.Errorf("getCvhPlaylistURL get %s: %w", refer, gateways.ErrNotFoundMetaData)
	}

	return fmt.Sprintf("https://plapi.cdnvideohub.com/api/v1/player/sv/playlist?pub=%s&aggr=%s&id=%s", pubID, aggr, titleID), nil
}

func playerContent(ctx context.Context, c *http.Client, refer, url string) (*entities.Season, error) {
	doc, baseURL, err := fetchPlayerDoc(ctx, c, url, refer)
	if err != nil{
		return nil, err
	}
	providers :=  doc.Find(`button[data-anime-player-target="provider"]`)
	if providers.Length() == 0{
		cause := doc.Find(`.player-video__online .h5`).First().Text()
		cause = strings.TrimSpace(cause) 
		if cause != "" && utf8.RuneCountInString(cause) <= 100{
			uerr := &entities.UserError{
				Msg: fmt.Sprintf("Видео недоступны по причине: %s", cause),
			}
			return nil, fmt.Errorf("playerContent get %s: %w", url, uerr)
			}
		return nil, fmt.Errorf("playerContent get %s: %w", url, gateways.ErrNotVideo)
		}
		
	
	
	divPlayerVideo := doc.Find("div.player-video").First()
	stringtotalEpisodes, find :=  divPlayerVideo.First().Attr("data-anime-player-episodes-total-value")
	if !find{
		return nil, fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, gateways.ErrNetwork, err)
	}
	totalEpisodes, err := strconv.Atoi(stringtotalEpisodes)
	if err != nil{
		return nil, fmt.Errorf("playerContent get %s: %w: %w", url, entities.ErrUnknown, err)
	}
	var pages []episodePage
	episodesIDs := make(map[int]string, totalEpisodes)
	if totalEpisodes > 1{
		parseEpisodes(doc, episodesIDs)
		if totalEpisodes > 100{
			path, ok := divPlayerVideo.Attr("data-anime-player-episodes-url-value")
			if !ok{
				return nil, fmt.Errorf("playerContent get %s: %w", url, gateways.ErrNotVideo)
			}
			rawPage, ok := divPlayerVideo.Attr("data-anime-player-episodes-pages-value")
			if !ok{
				return nil, fmt.Errorf("playerContent get %s: %w", url, gateways.ErrNotVideo)
			}
			if err := json.Unmarshal([]byte(rawPage), &pages); err != nil{
				return nil, fmt.Errorf("playerContent get %s: %w: %w", url, gateways.ErrSiteParse, err)
			}
			if len(pages) > 1{
				for _, p := range pages[1:]{
					url := baseURL + path + "?number=" + strconv.Itoa(p.FirstNumber)
					if err := parsePage(ctx, url, refer, c, episodesIDs); err != nil{
						return nil, err
					}
				}
			}
		}
	}
	season := entities.NewSeason(1, nil)
	var iframeCVHLink string
	var cvhLinkFind bool
	providers.Each(func (_ int, s *goquery.Selection)  {
		slug, ok := s.Attr("data-provider-slug")
		if !ok{
			return 
		}
		voice, ok := s.Attr("data-translation-title")
		if !ok{
			return 
		}	
		link, ok := s.Attr("data-player")
		if !ok{
			return 
		}
		if strings.HasPrefix(link, "//"){
			link = "https:" + link
		}
		var player *entities.Player
		switch slug{
		case "cvh":
			if cvhLinkFind {
				return 
			}
			iframeCVHLink = link
			cvhLinkFind = true
			return 
		case "kodik":
			player = entities.NewPlayer(1, nil)
			player.Episodes[1]= link
			for num, epID := range episodesIDs{
				if num == 1{
					continue
				}
				player.Episodes[num] = baseURL + "/player/videos/" + epID
			}
		case "aniboom":
			player = entities.NewPlayer(2, nil)
			if totalEpisodes == 1{
				player.Episodes[1] = link
			}else{
			u, err := neturl.Parse(link)
			if err != nil{
				return 
			}
			episod := u.Query() //мапа кьвери параметры первого эпизода
			for num := range episodesIDs{
				episod.Set("episode", strconv.Itoa(num))
				u.RawQuery = episod.Encode() // записываем новую серию
				player.Episodes[num] = u.String()
			}
		}
		default:
			return 
		}
		studio, ok := season.VoiceTypes[voice]
		if !ok{
			studio = entities.NewVoiceStudio(nil)
			season.VoiceTypes[voice] = studio
		}
		studio.Players[slug] = player

	})

	if cvhLinkFind{
		cvhLink, err := getCvhPlaylistURL(ctx, c, iframeCVHLink, refer)
		if err != nil{
			slog.Error("parse cvhURL failed", "err", err)
		}
		CvhSeason, err := CvhPlayerEpisodesParse(c, cvhLink, "https://animego.me", ctx)
		if err == nil && len(CvhSeason) > 0 && CvhSeason[0] != nil{
		cvh := CvhSeason[0]
		for studioname, studiocvh := range cvh.VoiceTypes{
			if _, ok := season.VoiceTypes[studioname]; !ok{
				season.VoiceTypes[studioname] = studiocvh
				continue
				}
			for playerName, p := range studiocvh.Players{
				season.VoiceTypes[studioname].Players[playerName] = p
				}
			}
		}
	}

	if len(season.VoiceTypes) == 0 {
		return nil, fmt.Errorf("playerContent get %s: %w", refer, gateways.ErrNotVideo)
	}
	return season, nil
}

func (k * Kodik)AnimeGoforKodik(ctx context.Context, c * http.Client, KodikUrl, refer, voice string)(string, error){ //функция для получения ссылки для кодика из плеера
	if strings.HasPrefix(KodikUrl, "https://kodikplayer.com/seria"){
		return KodikUrl, nil
	}
	doc, _, err := fetchPlayerDoc(ctx, c, KodikUrl, refer)
	if err != nil{
		return "", err
	}
	providers :=  doc.Find(`button[data-anime-player-target="provider"]`)
	if providers.Length() == 0{
		cause := doc.Find(`.player-video__online .h5`).First().Text()
		return "", fmt.Errorf("AnimeGoforKodik get %s: %w: %s", refer, gateways.ErrNotVideo, cause)
	}
	var link string
	providers.Each(func (_ int, s *goquery.Selection)  {
		slug, ok := s.Attr("data-provider-slug")
		if !ok{
			return 
		}
		
		voicetitle, ok := s.Attr("data-translation-title")
		if !ok{
			return 
		}	
		if slug == "kodik" && voicetitle == voice{
			link, ok = s.Attr("data-player")
			if !ok{
				return 
			}
			if strings.HasPrefix(link, "//"){
				link = "https:" + link
			}

		}
	})
	if link == ""{
		return "", fmt.Errorf("AnimeGoforKodik get %s: %w", refer, gateways.ErrNotVideo)
	}
	return link, nil
}

func (s *ScraperAnimeGo) Parse(ctx context.Context, url *neturl.URL) (any, error) {
	if url.Hostname() != "animego.me"{
		return nil, entities.ErrNotSupport
	}
	client := s.client
	
	animeLDJSON, err := animeContentUrl(url.String(), client, ctx); 
	if err != nil {
		return nil, err
	}

	season, err := playerContent(ctx, client, url.String(), animeLDJSON.Path ) 
	if err != nil {
		return nil, err
	}

	seasons := []*entities.Season{season}
	return entities.NewSeries(url.String(), animeLDJSON.Name, animeLDJSON.Image, seasons), nil
}
