package domain

const (
	CategoryPitch     = "Pitch"
	CategoryModelagem = "Modelagem"
	CategoryFigma     = "Figma"
)

type DeliveryItem struct {
	ID        string `json:"id"`
	Category  string `json:"category"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	Critical  bool   `json:"critical"`
}

// DefaultDeliveries returns the standard GS checklist items per VR-06.
func DefaultDeliveries() []DeliveryItem {
	return []DeliveryItem{
		// Pitch
		{ID: "pitch-bmc", Category: CategoryPitch, Title: "Business Model Canvas", Critical: true},
		{ID: "pitch-slides", Category: CategoryPitch, Title: "Slides de apresentação", Critical: true},
		{ID: "pitch-script", Category: CategoryPitch, Title: "Script do pitch (2 min)", Critical: false},
		{ID: "pitch-video", Category: CategoryPitch, Title: "Vídeo de demonstração", Critical: false},
		// Modelagem
		{ID: "model-arch", Category: CategoryModelagem, Title: "Diagrama de arquitetura", Critical: true},
		{ID: "model-er", Category: CategoryModelagem, Title: "Diagrama ER / modelo de dados", Critical: true},
		{ID: "model-docs", Category: CategoryModelagem, Title: "Documentação técnica", Critical: false},
		// Figma
		{ID: "figma-proto", Category: CategoryFigma, Title: "Protótipo navegável (fluxo principal)", Critical: true},
		{ID: "figma-onboard", Category: CategoryFigma, Title: "Telas de onboarding", Critical: false},
		{ID: "figma-readme", Category: CategoryFigma, Title: "README do repositório", Critical: false},
	}
}

func Categories() []string {
	return []string{CategoryPitch, CategoryModelagem, CategoryFigma}
}
