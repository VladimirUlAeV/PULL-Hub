package scraper

import (
	"Hub/internal/entities"
	"Hub/internal/gateways"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type CVH struct{
	Client *http.Client
}

func NewCVH(c *http.Client) *CVH{
	return &CVH{
		Client: c,
	}
}

type items struct{
	VkId string `json:"vkId"`
	VoiceStudio string`json:"voiceStudio"`
	VoiceType string `json:"voiceType"` 
	Season int `json:"season"`
	Episod int `json:"episode"`
}

type episodesJson struct{
	TitleName string `json:"titleName"`
	Items  []items `json:"items"`
}

type videoM3u8 struct{
	Status string `json:"status"`
	Source struct{
		HlsUrl string `json:"hlsUrl"`
	} `json:"sources"`
}

func CvhPlayerEpisodesParse(c *http.Client, url string, refer string, ctx context.Context)([]*entities.Season ,error){
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil{
		return nil, fmt.Errorf("CvhPlayerEpisodesParse get %s: %w: %w", url, entities.ErrUnknown, err)
	}

	r.Header.Set("accept","application/json")
	r.Header.Set("accept-language","ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	r.Header.Set("origin", refer)
	r.Header.Set("referer", refer)
	r.Header.Set("sec-ch-ua", `"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"`)
	r.Header.Set("user-agent","Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	res, err := c.Do(r)
	if err != nil{
		return nil, fmt.Errorf("CvhPlayerEpisodesParse get %s: %w: %w", url, gateways.ErrNetwork, err)
	}
	if res.StatusCode != http.StatusOK{
		return nil, fmt.Errorf("CvhPlayerEpisodesParse get %s: %w: %d", url, gateways.ErrNetwork, res.StatusCode)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil{
		return nil, fmt.Errorf("CvhPlayerEpisodesParse get %s: %w: %w", url, entities.ErrUnknown, err)
	}

	var episodesData episodesJson
	if err := json.Unmarshal(body, &episodesData); err != nil{
		return nil, fmt.Errorf("CvhPlayerEpisodesParse get %s: %w: %w", url, gateways.ErrSiteParse, err)
	}
	
	var allSeason []*entities.Season
	var actualSeason *entities.Season
	countSeasons := -1
	for _, item := range episodesData.Items {
		if item.Season != countSeasons{
			countSeasons = item.Season 
			found := false
			for _, season := range allSeason{
				if season.Number == item.Season{
					actualSeason = season
					found = true 
					break
				}
			}
			if !found{
				actualSeason = entities.NewSeason(item.Season, nil)
				allSeason = append(allSeason, actualSeason)
			}
		
			
		}
		voice := item.VoiceStudio
		if voice == ""{
			voice = item.VoiceType
		}

		voiceStudio, ok := actualSeason.VoiceTypes[voice]
		if !ok {
			voiceStudio = entities.NewVoiceStudio(nil)
			actualSeason.VoiceTypes[voice] = voiceStudio
		}

		player, ok := voiceStudio.Players["cvh"]
		if !ok{
			player = entities.NewPlayer(2, nil)
			voiceStudio.Players["cvh"] = player
		}
		
		if _, ok = player.Episodes[item.Episod]; !ok{
			player.Episodes[item.Episod] = item.VkId
		}
	}
	
	
	return allSeason, nil
}

func (cvh *CVH)VideoThread(ctx context.Context, name, idVideo, refer string, meta map[string]string) (string, error){
	if name != "cvh"{
		return "", entities.ErrNotSupport
	}
	c := cvh.Client
	
	url := 	"https://plapi.cdnvideohub.com/api/v1/player/sv/video/" + idVideo
	
	r, err := http.NewRequestWithContext(ctx,http.MethodGet, url, nil)
	if err != nil{
		return "", fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, entities.ErrUnknown, err)
	}

	r.Header.Set("accept", "application/json")
	r.Header.Set("accept-language","ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	r.Header.Set("origin", refer)
	r.Header.Set("sec-ch-ua",`"Not-A.Brand";v="99", "Google Chrome";v="157", "Chromium";v="157"`)
	r.Header.Set("user-agent","Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")

	res, err := c.Do(r)
	if err != nil{
		return "", fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, gateways.ErrNetwork, err) 
	}
	
	body, err := io.ReadAll(res.Body)
	if err != nil{
		return "", fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, entities.ErrUnknown, err)
	}

	var videoM3u8 videoM3u8

	if err := json.Unmarshal(body, &videoM3u8); err != nil{
		return "", fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, gateways.ErrSiteParse, err)
	}
	
	if videoM3u8.Status != "STATUS_OK" || videoM3u8.Source.HlsUrl == ""{
		return "", fmt.Errorf("CvhVideoThread get %s: %w: %w", refer, gateways.ErrNotVideo, gateways.ErrNotFoundMetaData)
	}
	return videoM3u8.Source.HlsUrl, nil
}
