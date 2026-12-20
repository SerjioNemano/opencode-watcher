package usage

type Handler struct {
	repo     *Repository
	renderer *Renderer
}

func NewHandler(repo *Repository, renderer *Renderer) *Handler {
	return &Handler{
		repo:     repo,
		renderer: renderer,
	}
}

func (h *Handler) Execute() error {
	report, err := h.repo.GetUsageReport()
	if err != nil {
		return err
	}

	h.renderer.Render(report)
	return nil
}
