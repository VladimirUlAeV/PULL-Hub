package usecases

import (
	"fmt"
	"sync"

	"Hub/internal/entities"
)

type Setting struct {
	actualConfig entities.Config
	json         CfgGateways
	fileExplorer OSfileExplorer
	Mutex        sync.RWMutex
	updateLog	UpdateLog
}

type CfgGateways interface {
	Read() (entities.Config, error)
	Write(cfg entities.Config) error
}

type UpdateLog interface{
	SetEnabled(enabled bool)error
}

type OSfileExplorer interface{
	OpenDialog(string) (string, error)
}


func (s * Setting)checkData(cfg entities.Config) error {
	if cfg.SaveDefault == ""{
		return entities.ErrSaveDefault
	}
	if cfg.DefaultQuality < entities.Q720p {
		return entities.ErrQualitySetting
	}

	return nil
}

func NewSetting(cfgGateways CfgGateways, l UpdateLog, f OSfileExplorer) *Setting {
	cfg, err := cfgGateways.Read()
	if err != nil {
		cfg = entities.NewDefaultConfig()
	}
	return &Setting{
		actualConfig: cfg,
		json:         cfgGateways,
		fileExplorer: f,
		Mutex:        sync.RWMutex{},
		updateLog: l,
	}
}

func (s *Setting) Get() entities.Config{
	s.Mutex.RLock()
	defer s.Mutex.RUnlock()
	return s.actualConfig
}

func (s *Setting) Update(cfg entities.Config) error {
	if err := s.checkData(cfg); err != nil {
		return filterErr(entities.ErrUpdateSetting)
	}
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	if err := s.json.Write(cfg); err != nil {
		return filterErr(fmt.Errorf("Ошибка записи в файл конфига по причине %w, UserErr: %w", err, entities.ErrUpdateSetting))
	}
	if cfg.WriteLog != s.actualConfig.WriteLog{
		if err := s.updateLog.SetEnabled(cfg.WriteLog); err != nil{
			return filterErr(err)
		}
	}
	s.actualConfig = cfg
	return nil
}

func (s *Setting) Reset() error {
	d := entities.NewDefaultConfig()
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	if err := s.json.Write(d); err != nil {
		return filterErr(fmt.Errorf("Не удалось сохранить настройки по умолчанию в файл по причине %w, UserErr: %w", err, entities.ErrResetSetting))
	}
	s.actualConfig = d
	return nil
}

func (s *Setting) OpenExpWindow()(string, error){
	s.Mutex.RLock()
	c := s.actualConfig.SaveDefault
	s.Mutex.RUnlock()
	path, err := s.fileExplorer.OpenDialog(c)
	if err != nil{
		filterErr(err)
	}
	return path, nil
}