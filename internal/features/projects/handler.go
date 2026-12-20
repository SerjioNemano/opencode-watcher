package projects

import (
	"fmt"
	"opencode-watcher/internal/navigation"

	"github.com/manifoldco/promptui"
)

type Handler struct {
	repo        *Repository
	renderer    *Renderer
	maxProjects int
}

func NewHandler(repo *Repository, renderer *Renderer, maxProjects int) *Handler {
	return &Handler{
		repo:        repo,
		renderer:    renderer,
		maxProjects: maxProjects,
	}
}

func (h *Handler) Execute() error {
	for {
		projects, err := h.repo.GetTopProjects(h.maxProjects)
		if err != nil {
			return err
		}

		if len(projects) == 0 {
			fmt.Println("\n📭 No projects found. Run opencode in some directories first.")
			return nil
		}

		h.renderer.RenderProjectsList(projects)

		items := make([]string, len(projects)+1)
		for i, p := range projects {
			name := h.renderer.formatProjectName(&p)
			items[i] = fmt.Sprintf("%s (%d sessions, %s burned)",
				name, p.Sessions, h.renderer.FormatTokens(p.Burned))
		}
		items[len(projects)] = "← Back to main menu"

		prompt := promptui.Select{
			Label: "Выберите проект для детального просмотра",
			Items: items,
			Size:  10,
		}

		idx, _, err := prompt.Run()
		if err != nil {
			if err == promptui.ErrInterrupt || err == promptui.ErrEOF {
				return nil
			}
			return err
		}

		if idx == len(projects) {
			return navigation.ErrBackToMain
		}

		selectedProject := projects[idx]
		if err := h.showProjectDetails(selectedProject.ID); err != nil {
			return err
		}
	}
}

func (h *Handler) showProjectDetails(projectID string) error {
	details, err := h.repo.GetProjectDetails(projectID)
	if err != nil {
		return err
	}

	h.renderer.RenderProjectDetails(details)

	prompt := promptui.Select{
		Label: "Что дальше?",
		Items: []string{
			"← Back to projects list",
			"← Back to main menu",
		},
	}

	idx, _, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt || err == promptui.ErrEOF {
			return nil
		}
		return err
	}

	if idx == 0 {
		return nil
	}

	return navigation.ErrBackToMain
}
