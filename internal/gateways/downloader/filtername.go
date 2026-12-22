package downloader

import (
	"Hub/internal/entities"
	"fmt"
	"strings"
	"unicode/utf8"
)

var StopSymbol = strings.NewReplacer(
	":", "",
	"?", "",
	"*", "",
	`"`, "",
	"|", "",
	"<", "",
	">", "",
)

const(
	maxWinPath   = 260 // лимит длины пути в windows
	ytdlpReserve = 40  // запас под "\", ".f137.mp4.part", ".ytdl" и т.д.
	maxFileRunes = 100 // защита от лимита 255 байт на Linux для кириллицы
)

// FilterLenName функция для фильтраций от запрещенных символов, а также длины имени файла
func (d * Downloader) FilterLenName(dir, name string)(string, error){
	name = StopSymbol.Replace(name)
	if dir == ""{
		return strings.TrimRight(name, " ."), nil
	}

	available := maxWinPath - utf8.RuneCountInString(dir) - ytdlpReserve
	if available > maxFileRunes{
		available = maxFileRunes
	}
	if available < 12{ 
		return "", fmt.Errorf("Путь слишком длинный (%s): %w", dir, entities.ErrDownloadTooLongPath)
	}
	runes := []rune(name)
	if len(runes) > available{
		suffixLen := min(20, available/2)
		prefixLen := available - suffixLen - 3 // 3 символа для многоточия
		prefix := strings.TrimRight(string(runes[:prefixLen]), " .")
		suffix := strings.TrimSpace(string(runes[len(runes) - suffixLen:]))
		name = prefix + "..." + suffix
	} 

	return strings.TrimRight(name, " ."), nil
}