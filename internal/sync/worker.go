package sync

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"shelfer-pos/internal/api"
	"shelfer-pos/internal/domain"
	"shelfer-pos/internal/repository"
)

type Worker struct {
	syncRepo  *repository.SyncRepo
	sessRepo  *repository.SessionRepo
	apiClient *api.Client
	stopCh    chan struct{}
	running   bool
}

func NewWorker(syncRepo *repository.SyncRepo, sessRepo *repository.SessionRepo, apiClient *api.Client) *Worker {
	return &Worker{
		syncRepo:  syncRepo,
		sessRepo:  sessRepo,
		apiClient: apiClient,
		stopCh:    make(chan struct{}),
	}
}

func (w *Worker) Start() {
	if w.running {
		return
	}
	w.running = true
	w.stopCh = make(chan struct{})
	go w.loop()
}

func (w *Worker) Stop() {
	if !w.running {
		return
	}
	w.running = false
	close(w.stopCh)
}

func (w *Worker) IsRunning() bool { return w.running }

func (w *Worker) loop() {
	syncTicker := time.NewTicker(30 * time.Second)
	heartbeatTicker := time.NewTicker(5 * time.Minute)
	defer syncTicker.Stop()
	defer heartbeatTicker.Stop()

	w.processQueue()

	for {
		select {
		case <-w.stopCh:
			return
		case <-syncTicker.C:
			w.processQueue()
		case <-heartbeatTicker.C:
			w.sendHeartbeat()
		}
	}
}

func (w *Worker) processQueue() {
	events, err := w.syncRepo.GetPending(20)
	if err != nil || len(events) == 0 {
		return
	}

	session, err := w.sessRepo.Get()
	if err != nil || session == nil || session.DeviceID == "" {
		return
	}

	baseURL := w.sessRepo.GetConfig("backend_url")
	if baseURL == "" {
		return
	}

	var syncInputs []map[string]any
	for _, evt := range events {
		var payload json.RawMessage
		json.Unmarshal([]byte(evt.PayloadJSON), &payload)
		syncInputs = append(syncInputs, map[string]any{
			"event_id":       evt.EventID,
			"event_type":     evt.EventType,
			"aggregate_type": evt.EventType,
			"aggregate_id":   "",
			"payload":        payload,
		})
	}

	bodyJSON, _ := json.Marshal(map[string]any{
		"device_id": session.DeviceID,
		"events":    syncInputs,
	})

	respBody, status, err := w.apiClient.AuthedPost(baseURL+"/api/v1/sync/events", bodyJSON)
	if err != nil {
		// Check if this is an auth failure (refresh failed)
		if status == 401 {
			log.Println("sync worker: auth expired, stopping")
			w.sessRepo.SetConfig("auth_valid", "false")
			w.Stop()
		}
		for _, evt := range events {
			w.syncRepo.MarkFailed(evt.ID, err.Error())
		}
		return
	}

	if status != 200 {
		for _, evt := range events {
			w.syncRepo.MarkFailed(evt.ID, fmt.Sprintf("HTTP %d: %s", status, string(respBody)))
		}
		return
	}

	var result struct {
		Data struct {
			Results []struct {
				EventID string `json:"event_id"`
				Status  string `json:"status"`
				Error   string `json:"error"`
			} `json:"results"`
		} `json:"data"`
	}
	json.Unmarshal(respBody, &result)

	for _, r := range result.Data.Results {
		for _, evt := range events {
			if evt.EventID == r.EventID {
				if r.Status == "processed" || r.Status == "skipped" {
					w.syncRepo.MarkSynced(evt.ID)
				} else {
					w.syncRepo.MarkFailed(evt.ID, r.Error)
				}
			}
		}
	}
}

func (w *Worker) sendHeartbeat() {
	session, err := w.sessRepo.Get()
	if err != nil || session == nil {
		return
	}
	payload, _ := json.Marshal(map[string]string{"app_version": "1.0.0"})
	w.syncRepo.Create(&domain.SyncEvent{
		ID:          uuid.New().String(),
		EventID:     fmt.Sprintf("hb-%s", uuid.New().String()[:8]),
		EventType:   "device.heartbeat",
		PayloadJSON: string(payload),
		Status:      "pending",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	})
}

func (w *Worker) RetryNow() {
	go w.processQueue()
}
