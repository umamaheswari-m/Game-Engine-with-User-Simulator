package mock

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type Response struct {
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

func StartMockUsers(n int) {

	var wg sync.WaitGroup

	for i := 1; i <= n; i++ {

		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			// random delay 10–1000 ms

			delay := r.Intn(990) + 10
			time.Sleep(time.Duration(delay) * time.Millisecond)

			answers := []string{"yes", "no"}

			resp := Response{
				UserID: fmt.Sprintf("user-%d", id),
				Answer: answers[r.Intn(len(answers))],
			}

			body, _ := json.Marshal(resp)

			http.Post(
				"http://localhost:8080/submit",
				"application/json",
				bytes.NewBuffer(body),
			)

		}(i)
	}

	wg.Wait()
}
