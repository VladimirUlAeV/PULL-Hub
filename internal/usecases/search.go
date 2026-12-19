package usecases

import (
	"Hub/internal/entities"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
)

type Parse interface{
	Parse(ctx context.Context, url *url.URL) (any, error)
}

type SearchUsCas struct{
	providers []Parse
}

func NewSearchUsCas(providers ...Parse) *SearchUsCas{
	return &SearchUsCas{
		providers: providers,
	}
}

func validUrl(link string)(*url.URL, error){
	source := strings.TrimSpace(link)
	if source == ""{
		return nil, ErrEmptyUrl
	}
	u, err := url.Parse(source)
	if err != nil{
		return nil, fmt.Errorf("%w: %w", ErrInvalidUrl, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("%w", ErrInvalidUrl)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("%w", ErrInvalidUrl)
	}
	return u, nil
}

func (s * SearchUsCas) Search(ctx context.Context, rawlink string)(*entities.SearchResult, error){
	link, err := validUrl(rawlink)
	if err != nil{
		slog.Error("ошибка проверки ссылки", "url", rawlink, "err", err)
		return nil, ErrInvalidUrl
	}

	ctx, cancel := context.WithTimeout(ctx, 10 * time.Second)
	defer cancel()
	for _, p := range s.providers{
		data, err := p.Parse(ctx, link)
		if err != nil{
			if errors.Is(err, entities.ErrNotSupport){
				continue
			}
			
			slog.Error("", "err", err)
			return nil, extractUserError(err)
		}
		switch d := data.(type){
		case *entities.Series:
			result := entities.NewSeriesResult(d)
			slog.Info("успешный поиск", "url", link.String())
			return  result, nil
		default:
			slog.Error("неизвестный тип данных от парсера", "type", fmt.Sprintf("%T", data))
			return nil, entities.ErrUnknown
		}
	}


	slog.Warn("источник не поддерживается", "url", link.String())
	
	return nil, entities.ErrNotSupport
}