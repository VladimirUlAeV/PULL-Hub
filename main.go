package main

import (
	"Hub/internal/delivery/wails"
	"Hub/internal/gateways"
	"Hub/internal/gateways/config"
	"Hub/internal/gateways/downloader"
	"Hub/internal/gateways/explorer"
	"Hub/internal/gateways/scraper"
	"Hub/internal/gateways/sqlite"
	"Hub/internal/usecases"
	"Hub/pkg"
	"context"
	"embed"
	"fmt"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS


func run() error{ //функция для сохранения логера
	logFile, err := pkg.NewLogFileActions()
	if err != nil{
		return err
	}
	defer logFile.Close()
	logs := pkg.NewLogger(logFile) //логгер(файл для записи логов)
	slog.SetDefault(logs) 

	//Gateways структуры
	cfg, err := config.NewConfig()
	if err != nil{
		slog.Error("Критическая ошибка приложения", "err", err)
		return err
	}
	explorer := explorer.NewExplorer()
	c, err := gateways.NewClient()
	if err != nil{
		slog.Error("Критическая ошибка приложения", "err", err)
		return err
	}
	animeGo := scraper.NewScraperAnimeGo(c)
	downloader := downloader.NewDownloader(
		scraper.NewAnimeboom(c.Client),
		scraper.NewCVH(c.Client),
		scraper.NewKodik(c.Client),
	) 
	db, err := sqlite.NewDB(context.Background())
	if err != nil{
		slog.Error("Критическая ошибка приложения", "err", err)
		return err
	}

	//Front
	front := wails.NewFront() 

	//Usecases структуры
	setting := usecases.NewSetting(cfg, logFile, explorer)
	downloadManager := usecases.NewScheduler(setting, db, downloader, front)
	if err := downloadManager.Restore(); err != nil{
		slog.Error("Не удачная выгрузка сохраненых загрузок с БД", "err", err)
	}
	search := usecases.NewSearchUsCas(
		animeGo,
	)
	

	//Wails инициализация сервисов
	searchService := application.NewService(search)
	settingService := application.NewService(setting)
	downloadService := application.NewService(downloadManager)

	app := application.New(application.Options{
		Name:        "PULL Hub",
		Description: "Platform-Universal Link Loader",
		Services: []application.Service{
			searchService,
			settingService,
			downloadService,
			
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "PULL Hub",
		MinWidth:            1080,
		MinHeight:           660,
		Frameless:        true,
		DisableResize:	  true,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{
			BackdropType: application.Acrylic,
		},
		URL: "/",
	})

	if err := logFile.SetEnabled(setting.Get().WriteLog); err != nil{
		return err
	}

	if err := app.Run(); err != nil {
		return err 
	}

	return app.Run() 
}

func main() {
	if err := run(); err != nil {
		fmt.Println("Ошибка запуска программы:", err)
		os.Exit(1)
	}
}