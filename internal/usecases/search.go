package usecases

import (
	"Hub/internal/entities"
	"context"
	"errors"
	"fmt"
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
		return nil, entities.ErrEmptyUrl
	}
	u, err := url.Parse(source)
	if err != nil{
		return nil, fmt.Errorf("%w: %w", entities.ErrInvalidUrl, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, entities.ErrInvalidUrl
	}
	if u.Hostname() == "" {
		return nil, entities.ErrInvalidUrl
	}
	return u, nil
}

func (s * SearchUsCas) Search(ctx context.Context, rawlink string)(*entities.SearchResult, error){
	link, err := validUrl(rawlink)
	if err != nil{
		return nil, filterErr(err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10 * time.Second)
	defer cancel()
	for _, p := range s.providers{
		data, err := p.Parse(ctx, link)
		if err != nil{
			if errors.Is(err, entities.ErrNotSupport){
				continue
			}			
			return nil, filterErr(err)
		}
		switch d := data.(type){
		case *entities.Series:
			result := entities.NewSeriesResult(d)
			return result, nil
		default:
			return nil, filterErr(fmt.Errorf("неизвестный тип данных от парсера: %T", data))
		}
	}

	return nil, filterErr(entities.ErrNotSupport)
}