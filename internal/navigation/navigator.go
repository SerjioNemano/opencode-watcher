package navigation

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
)

type Screen int

const (
	ScreenProjects Screen = iota
	ScreenExit
)

var ErrBackToMain = fmt.Errorf("back to main menu")

func IsBackToMain(err error) bool {
	return err == ErrBackToMain
}

type Navigator struct {
	handlers map[Screen]func() error
}

func NewNavigator() *Navigator {
	return &Navigator{
		handlers: make(map[Screen]func() error),
	}
}

func (n *Navigator) Register(screen Screen, handler func() error) {
	n.handlers[screen] = handler
}

func (n *Navigator) Run() error {
	for {
		screen, err := n.showMainMenu()
		if err != nil {
			return err
		}

		if screen == ScreenExit {
			fmt.Println("👋 Goodbye!")
			return nil
		}

		if handler, ok := n.handlers[screen]; ok {
			if err := handler(); err != nil {
				if IsBackToMain(err) {
					continue
				}
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		}
	}
}

func (n *Navigator) showMainMenu() (Screen, error) {
	items := []struct {
		Name   string
		Screen Screen
	}{
		{"📁 Projects", ScreenProjects},
		{"🚪 Exit", ScreenExit},
	}

	names := make([]string, len(items))
	for i, item := range items {
		names[i] = item.Name
	}

	prompt := promptui.Select{
		Label: "Выберите раздел",
		Items: names,
		Size:  len(items),
	}

	idx, _, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt || err == promptui.ErrEOF {
			return ScreenExit, nil
		}
		return ScreenExit, err
	}

	return items[idx].Screen, nil
}
