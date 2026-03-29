package generator

import (
	"fmt"
	"log"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// SubmitPrompt enters a prompt into the page textarea and clicks the generate button.
func SubmitPrompt(page *rod.Page, prompt string) error {
	// Find and clear the textarea
	textarea, err := page.Element("textarea")
	if err != nil {
		return fmt.Errorf("textarea not found: %w", err)
	}

	// Select all existing text and clear it
	if err := textarea.SelectAllText(); err != nil {
		return fmt.Errorf("failed to select text: %w", err)
	}
	if err := textarea.Input(""); err != nil {
		return fmt.Errorf("failed to clear textarea: %w", err)
	}

	// Focus the textarea
	if err := textarea.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to focus textarea: %w", err)
	}

	// Use CDP Input.insertText to type the prompt (avoids automation detection)
	if err := (proto.InputInsertText{Text: prompt}).Call(page); err != nil {
		return fmt.Errorf("failed to insert prompt text: %w", err)
	}

	log.Printf("[submitter] entered prompt: %.50s...", prompt)

	// Find the submit button by filtering buttons with y > 680
	buttons, err := page.Elements("button")
	if err != nil {
		return fmt.Errorf("failed to find buttons: %w", err)
	}

	for _, btn := range buttons {
		shape, err := btn.Shape()
		if err != nil {
			continue
		}
		if len(shape.Quads) == 0 || len(shape.Quads[0]) < 2 {
			continue
		}
		// Quads[0] is [x1,y1, x2,y2, x3,y3, x4,y4]; index 1 is y of first corner
		yCoord := shape.Quads[0][1]
		if yCoord > 680 {
			if err := btn.Click(proto.InputMouseButtonLeft, 1); err != nil {
				return fmt.Errorf("failed to click submit button: %w", err)
			}
			log.Println("[submitter] clicked submit button")
			return nil
		}
	}

	return fmt.Errorf("submit button not found (no button with y > 680)")
}
