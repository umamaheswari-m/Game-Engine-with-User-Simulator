package main

import (
	"fmt"
	"net/http"

	"quiz_game/api"
	"quiz_game/mock"
	game "quiz_game/server"
)

func main() {

	engine := game.NewGameEngine()
	engine.Start()

	apiHandler := api.NewAPI(engine)

	http.HandleFunc("/submit", apiHandler.SubmitHandler)

	go func() {
		fmt.Println("Server started on :8080")
		http.ListenAndServe(":8080", nil)
	}()

	// start mock users
	mock.StartMockUsers(1000)

	// all mock users finished sending requests
	close(engine.ResponseChan)

	// wait for engine to finish
	engine.Wait()
}
