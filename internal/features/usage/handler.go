package usage

type Handler struct {
	storage  *Storage
	renderer *Renderer
}

func NewHandler(storage *Storage, renderer *Renderer) *Handler {
	return &Handler{
		storage:  storage,
		renderer: renderer,
	}
}

func (h *Handler) Execute() error {
	report, err := h.storage.GetUsageReport()
	if err != nil {
		return err
	}

	h.renderer.Render(report)
	return nil
}
