package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
	"tallybird/internal/db"
	"tallybird/internal/models"
)

type Server struct {
	nc *nats.Conn
	db *db.DB
}

func NewServer(natsURL string, dbConn *db.DB) (*Server, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &Server{
		nc: nc,
		db: dbConn,
	}, nil
}

func (s *Server) Start() error {
	if _, err := s.nc.Subscribe("tallybird.add", s.handleAdd); err != nil {
		return fmt.Errorf("failed to subscribe to tallybird.add: %w", err)
	}

	if _, err := s.nc.Subscribe("tallybird.list", s.handleList); err != nil {
		return fmt.Errorf("failed to subscribe to tallybird.list: %w", err)
	}

	if _, err := s.nc.Subscribe("tallybird.show", s.handleShow); err != nil {
		return fmt.Errorf("failed to subscribe to tallybird.show: %w", err)
	}

	if _, err := s.nc.Subscribe("tallybird.view", s.handleView); err != nil {
		return fmt.Errorf("failed to subscribe to tallybird.view: %w", err)
	}

	slog.Info("NATS server started", "subjects", []string{"tallybird.add", "tallybird.list", "tallybird.show", "tallybird.view"})
	return nil
}

func (s *Server) Stop() {
	s.nc.Close()
}

func (s *Server) handleAdd(msg *nats.Msg) {
	ctx := context.Background()
	slog.Debug("received add request", "subject", msg.Subject)

	var req models.AddRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		s.sendError(msg, fmt.Errorf("invalid request: %w", err))
		return
	}

	tally, err := s.db.Add(req)
	if err != nil {
		s.sendError(msg, err)
		return
	}

	s.sendResponse(msg, tally)
	slog.DebugContext(ctx, "add request processed", "id", tally.ID, "topic", tally.Topic)
}

func (s *Server) handleList(msg *nats.Msg) {
	ctx := context.Background()
	slog.Debug("received list request", "subject", msg.Subject)

	var req models.ListRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		s.sendError(msg, fmt.Errorf("invalid request: %w", err))
		return
	}

	tallies, err := s.db.List(req)
	if err != nil {
		s.sendError(msg, err)
		return
	}

	s.sendResponse(msg, tallies)
	slog.DebugContext(ctx, "list request processed", "count", len(tallies))
}

func (s *Server) handleShow(msg *nats.Msg) {
	ctx := context.Background()
	slog.Debug("received show request", "subject", msg.Subject)

	var req models.ShowRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		s.sendError(msg, fmt.Errorf("invalid request: %w", err))
		return
	}

	tallies, err := s.db.Show(req.IDs)
	if err != nil {
		s.sendError(msg, err)
		return
	}

	s.sendResponse(msg, tallies)
	slog.DebugContext(ctx, "show request processed", "count", len(tallies))
}

func (s *Server) handleView(msg *nats.Msg) {
	ctx := context.Background()
	slog.Debug("received view request", "subject", msg.Subject)

	var req models.ViewRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		s.sendError(msg, fmt.Errorf("invalid request: %w", err))
		return
	}

	result, err := s.db.View(req)
	if err != nil {
		s.sendError(msg, err)
		return
	}

	s.sendResponse(msg, result)
	slog.DebugContext(ctx, "view request processed", "topic", result.Topic, "total", result.Total)
}

func (s *Server) sendResponse(msg *nats.Msg, data interface{}) {
	resp, err := json.Marshal(data)
	if err != nil {
		s.sendError(msg, fmt.Errorf("failed to marshal response: %w", err))
		return
	}

	if err := msg.Respond(resp); err != nil {
		slog.Error("failed to send response", "error", err)
	}
}

func (s *Server) sendError(msg *nats.Msg, err error) {
	errorResp := map[string]string{"error": err.Error()}
	data, _ := json.Marshal(errorResp)
	if respondErr := msg.Respond(data); respondErr != nil {
		slog.Error("failed to send error response", "error", respondErr)
	}
}
