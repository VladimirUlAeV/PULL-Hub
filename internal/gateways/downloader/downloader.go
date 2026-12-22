package downloader

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"Hub/internal/entities"
)

type Downloader struct {
	Players []Players
}

func NewDownloader(p ...Players) *Downloader {
	return &Downloader{
		Players: p,
	}
}

type Players interface {
	VideoThread(ctx context.Context, name, Url, refer string, Meta map[string]string) (string, error)
}

func (d *Downloader) Download(ctx context.Context, source string, info entities.DownloadFileInfo, player string, dir string, quality entities.Quality, Meta map[string]string, OnProgress func(progress float64, speed string)) error {
	var link string
	for _, p := range d.Players {
		m3u8, err := p.VideoThread(ctx, player, info.Url, source, Meta)
		if err != nil {
			if errors.Is(err, entities.ErrNotSupport) {
				continue
			}

			return err
		}
		link = m3u8
		break
	}
	if link == ""{
		return entities.ErrNotSupport
	}
	fileName, err := d.FilterLenName(dir, info.FileName)
	if err != nil{
		return err
	}
	outpurPath := filepath.Join(dir, fileName + ".%(ext)s")
	args := []string{ // аргументы строки для cmd
		"--newline",
		"--progress-template", "download:PROGRESS|%(progress._percent_str)s|%(progress._speed_str)s",
		"--continue",
		"-o", outpurPath,
	}
	mediatype := Meta["mediatype"]
	switch mediatype{
	case string(entities.MediaTypeMusic):
		args = append(args, "-x", "--audio-format", "mp3", "--audio-quality", "0", "--embed-thumbnail")
	default:
		args = append(args, "--merge-output-format", "mp4", "-S", "res:" + quality.String())
	}
	args = append(args, link)
	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	configureCmd(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr //ошибки yt-dlp, если он упадёт
	
	if err := cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "PROGRESS|"){
			value := strings.Split(line, "|")
			if len(value) >= 3{
				progress, err := strconv.ParseFloat(strings.Trim(strings.TrimSpace(value[1]), "%"), 64)
				if err != nil{
					continue
				}
				speed := strings.TrimSpace(value[2])
				if OnProgress != nil{
					OnProgress(progress, speed)
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil{
			return ctx.Err()
		}
		if stderr.String() != ""{
			return errors.New(stderr.String())
		}
		return err
	}

	return nil
}
