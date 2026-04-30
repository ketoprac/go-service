package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"go-service/response"
)

// Hacker News Item structure
type HNItem struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	By    string `json:"by"`
	Time  int64  `json:"time"`
}

// Job represents a formatted job listing
type Job struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Company   string `json:"company"`
	PostedAt  string `json:"posted_at"`
	SourceURL string `json:"source_url"`
}

const hnJobStoriesURL = "https://hacker-news.firebaseio.com/v0/jobstories.json"
const hnItemURLFormat = "https://hacker-news.firebaseio.com/v0/item/%d.json"

func JobsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.JSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	// 1. Fetch top job stories IDs
	resp, err := http.Get(hnJobStoriesURL)
	if err != nil {
		log.Printf("Error fetching job list: %v", err)
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch job list"})
		return
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error fetching job list: status code %d", resp.StatusCode)
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch job list"})
		return
	}
	defer resp.Body.Close()

	var jobIDs []int
	if err := json.NewDecoder(resp.Body).Decode(&jobIDs); err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to parse job list"})
		return
	}

	// Limit to top 10 recent jobs to keep the response fast
	limit := 10
	if len(jobIDs) < limit {
		limit = len(jobIDs)
	}
	jobIDs = jobIDs[:limit]

	var jobs []Job
	var wg sync.WaitGroup
	var mu sync.Mutex

	// 2. Fetch details for each job concurrently
	for _, id := range jobIDs {
		wg.Add(1)
		go func(jobID int) {
			defer wg.Done()
			
			itemResp, err := http.Get(fmt.Sprintf(hnItemURLFormat, jobID))
			if err != nil || itemResp.StatusCode != http.StatusOK {
				return
			}
			defer itemResp.Body.Close()

			var item HNItem
			if err := json.NewDecoder(itemResp.Body).Decode(&item); err == nil {
				// Format the job posting
				jobUrl := item.URL
				if jobUrl == "" {
					jobUrl = fmt.Sprintf("https://news.ycombinator.com/item?id=%d", item.ID)
				}

				job := Job{
					Title:     item.Title,
					URL:       jobUrl,
					Company:   item.By, // Usually the poster is from the company on HN
					PostedAt:  time.Unix(item.Time, 0).Format(time.RFC3339),
					SourceURL: fmt.Sprintf("https://news.ycombinator.com/item?id=%d", item.ID),
				}

				mu.Lock()
				jobs = append(jobs, job)
				mu.Unlock()
			}
		}(id)
	}

	wg.Wait()

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"source": "Hacker News Jobs",
		"count":  len(jobs),
		"jobs":   jobs,
	})
}
