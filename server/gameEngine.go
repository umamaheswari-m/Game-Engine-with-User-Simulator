package game

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Response struct {
	UserID string
	Answer string
}

type GameEngine struct {
	ResponseChan chan Response

	CorrectCount   int
	IncorrectCount int

	WinnerFound bool
	StartTime   time.Time
	wg          sync.WaitGroup
}


func NewGameEngine() *GameEngine {
	return &GameEngine{
		ResponseChan: make(chan Response, 2000),
		StartTime:    time.Now(),
	}
}

func (g *GameEngine) Start() {

	g.wg.Add(1)

	go func() {

		defer g.wg.Done()

		for resp := range g.ResponseChan {

			answer := strings.ToLower(resp.Answer)

			if answer == "yes" {
				g.CorrectCount++
			} else {
				g.IncorrectCount++
			}

			// winner detection
			if answer == "yes" && !g.WinnerFound {

				g.WinnerFound = true
				duration := time.Since(g.StartTime)

				fmt.Println("🎉 Winner:", resp.UserID)
				fmt.Println("⏱ Time to winner:", duration)
			}
		}

		// Final metrics
		fmt.Println("\n📊 Final Metrics:")
		fmt.Println("Correct:", g.CorrectCount)
		fmt.Println("Incorrect:", g.IncorrectCount)

	}()
}
func (g *GameEngine) Wait() {
	g.wg.Wait()
}
