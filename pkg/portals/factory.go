package portals

func GetPortal(name string) Portal {
	switch name {
	case "metalsucks":
		return MetalsucksPortal{}
	case "flashscore":
		return FlashscorePortal{}
	default:
		return nil
	}
}
