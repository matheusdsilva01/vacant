package etiquette

const (
	ProjectURL  = "https://github.com/voidxpurple/vacant"
	RobotsToken = "Vacant"
)

func UserAgent(version string) string {
	if version == "" {
		version = "dev"
	}
	return RobotsToken + "/" + version + " (+" + ProjectURL + ")"
}
