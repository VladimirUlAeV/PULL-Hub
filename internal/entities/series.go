package entities

type Quality int

const( //качество
	Q480p Quality = iota
	Q720p
	Q1080p
	Q1440p
	Q2160p
)

type Season struct{
	Number int `json:"number"`
	VoiceTypes map[string]*VoiceStudio `json:"voicetypes"`
}

type VoiceStudio struct{
	Players map[string]*Player `json:"players"`
}

type Player struct{
	Quality Quality `json:"quality"`
	Episodes map[int]string `json:"episodes"`
}

type Series struct{
	Source string `json:"source"`
	Name string `json:"name"`
	Picture string `json:"picture"`
	Seasons []*Season `json:"seasons"`
}

func (q Quality) String() string{
	switch q{
	case Q480p:
		return "480"
	case Q720p:
		return "720"
	case Q1080p:
		return "1080"
	case Q1440p:
		return "1440"
	case Q2160p:
		return "2160"
	default:
		return "Неизвестно"
	}
}

func NewSeries(source, name, picture string, seasons []*Season) *Series {
	if seasons == nil {
		seasons = make([]*Season, 0)
	}
	return &Series{
		Source:  source,
		Name:    name,
		Picture: picture,
		Seasons: seasons,
	}
}

func NewSeason(number int, voiceTypes map[string]*VoiceStudio) *Season {
	if voiceTypes == nil {
		voiceTypes = make(map[string]*VoiceStudio)
	}
	return &Season{
		Number:     number,
		VoiceTypes: voiceTypes,
	}
}

func NewVoiceStudio(players map[string]*Player) *VoiceStudio {
	if players == nil {
		players = make(map[string]*Player)
	}
	return &VoiceStudio{
		Players: players,
	}
}

func NewPlayer(quality Quality, episodes map[int]string) *Player {
	if episodes == nil {
		episodes = make(map[int]string)
	}
	return &Player{
		Quality:  quality,
		Episodes: episodes,
	}
}