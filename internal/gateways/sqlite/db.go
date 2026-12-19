package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"

	"Hub/internal/entities"
)

//go:embed schema.sql
var schemaSQL string

type DB struct {
	storage *sql.DB
	ctx context.Context
}

func NewDB(ctx context.Context) (*DB, error) { //контекст нужен для инициализаций БД таблиц
	dir, err := os.UserConfigDir()
	if err != nil{
		return nil, fmt.Errorf("Ошибка создания pull-hub.db файла: %w", err )
	}
	dir = filepath.Join(dir, "PULL Hub")
	if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "pull-hub.db"))
	if err != nil {
		return nil, err
	} else if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1) //Для включения очереди транзакций и запросов
	const pragmas = `
		PRAGMA foreign_keys = ON;
		PRAGMA journal_mode = WAL;
		PRAGMA busy_timeout = 5000;
	` //включение проверки внешних ключей, режим предзаписи(одновременно чтение и запись), время действия транзакций\запроса 
	if _, err := db.ExecContext(ctx, pragmas); err != nil{
		db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil{
		db.Close()
		return nil, err
	}
	
	return &DB{
		storage: db,
		ctx: ctx,
	}, nil
}

func (d *DB) New(ctx context.Context, state entities.DownloadState) error {
	rawinfostate, err := json.Marshal(state.Info)
	if err != nil{
		return err
	}

	argstate := []any{ //для сохранения экранизаций и избежаний проблем с другими типами данных, драйвер сам выберет для стринг экранизацию
		state.ID, 
		string(rawinfostate),                         
		state.Status,
		state.Total,
		state.Completed,
		state.Dir,
		state.Created.UnixMilli(),                          
	}
	qstate := `insert OR IGNORE into downloadstate(id, info, dstatus, total, completed, dir, created)
		  values(?, ?, ?, ?, ?, ?, ?)`
	transaction, err := d.storage.BeginTx(ctx, nil)
	if err != nil{
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, qstate, argstate...); err != nil{
		return err
	}

	qfile := `insert into downloadfile(fileid, stateid, info, dstatus, progress, speed, err)
		  	  values(?, ?, ?, ?, ?, ?, ?)`
	
	for _, file := range state.Items{
		rawfileinfo, err := json.Marshal(file.Info)
		if err != nil{
			continue
		}

		argsfile := []any{
			file.ID,
			state.ID, 
			string(rawfileinfo),
			file.Status,
			file.Progress,
			file.SpeedDownload,
			file.Err,
		}
		if _, err := transaction.ExecContext(ctx, qfile, argsfile...); err != nil{
			continue
		}
	}

	return transaction.Commit()
}

func (d *DB) Update(ctx context.Context, state entities.DownloadState) error {

	argstate := []any{                      
		state.Status,
		state.Total,
		state.Completed,
		state.ID,                           
	}
	qstate := `Update downloadstate 
	set dstatus = ?, total = ?, completed = ?
	where id = ?;`
	qfile := `Update downloadfile 
	set dstatus = ?, progress = ?, speed= ?, err = ?
	where stateid = ?`

	transaction, err := d.storage.BeginTx(ctx, nil)
	if err != nil{
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, qstate, argstate...); err != nil{
		return err
	}
	
	for _, file := range state.Items{
		argsfile := []any{
			file.Status,
			file.Progress,
			file.SpeedDownload,
			file.Err,
			state.ID, 
		}
		if _, err := transaction.ExecContext(ctx, qfile, argsfile...); err != nil{
			continue
		}
	}

	return transaction.Commit()
}

func (d *DB) Delete(ctx context.Context, stateID string) error {
	q := `delete from downloadstate where id = ?`

	if _, err := d.storage.ExecContext(ctx, q, stateID); err != nil{
		return err
	}

	return nil
}

func (d *DB) GetAllActive(ctx context.Context) ([]*entities.DownloadState, error) {
	var states []*entities.DownloadState
	qstate := `select id, info, dstatus, total, completed, dir, created from downloadstate`
	qfile := `select fileid, stateid, info, dstatus, progress, speed, err from downloadfile`
	
	rowsstate, err := d.storage.QueryContext(ctx, qstate)
	if err != nil{
		return nil, err
	}
	for rowsstate.Next(){
		var id string
		var info string
		var status int
		var total int
		var completed int
		var dir string
		var created int64

		if err := rowsstate.Scan(&id, &info, &status, &total, &completed, &dir, &created); err != nil{
			continue
		}
		if info == ""{
			continue
		}
		state, err := entities.NewDownloadStateForDB(id, dir, info, status, total, completed, created)
		if err != nil{
			continue
		}
		if state != nil{
			states = append(states, state)
		}
		
	}
	rowsstate.Close()
	if rowsstate.Err() != nil{
		return nil, rowsstate.Err()
	}

	rowsfiles, err := d.storage.QueryContext(ctx, qfile)
	if err != nil{
		return nil, err
	}

	for rowsfiles.Next(){
		var fileid string
		var stateid string
		var info string
		var status int
		var progress float64
		var speed string
		var err string

		if err := rowsfiles.Scan(&fileid, &stateid, &info, &status, &progress, &speed, &err); err != nil{
			continue
		}

		if info == ""{
			continue
		}

		for _, state := range states{
			if state.ID == stateid{
				file, err := entities.NewDonloadfileForBD(fileid, info, speed, err, status, progress)
				if err != nil{
					break 
				}
				_, i, ok := strings.Cut(fileid, "_")		
				if !ok{
					break
				}
				index, err := strconv.Atoi(i)
				if err != nil{
					break
				}
				if index > len(state.Items){
					break
				}

				state.Items[index] = file
				break
			}
		}

	}
	rowsfiles.Close()
	if rowsfiles.Err() != nil{
		return nil, rowsfiles.Err()
	}

	return states, nil
}
