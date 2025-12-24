package api

import (
	"net/http"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/service"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests
type Handler struct {
	electionService *service.ElectionService
	votingService   *service.VotingService
	tallyService    *service.TallyService
	authorityKeys   map[string]*crypto.AuthorityKeys // electionID -> keys
}

// NewHandler creates a new API handler
func NewHandler(electionService *service.ElectionService, votingService *service.VotingService, tallyService *service.TallyService) *Handler {
	return &Handler{
		electionService: electionService,
		votingService:   votingService,
		tallyService:    tallyService,
		authorityKeys:   make(map[string]*crypto.AuthorityKeys),
	}
}

// CreateElection handles POST /api/elections
func (h *Handler) CreateElection(c *gin.Context) {
	var req models.CreateElectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Validate
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Title is required",
			Code:  http.StatusBadRequest,
		})
		return
	}

	if len(req.Candidates) < 2 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "At least 2 candidates are required",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Set default times if not provided
	if req.StartTime.IsZero() {
		req.StartTime = time.Now()
	}
	if req.EndTime.IsZero() {
		req.EndTime = req.StartTime.Add(24 * time.Hour)
	}

	election, authorityKeys, err := h.electionService.CreateElection(
		req.Title,
		req.Description,
		req.Candidates,
		req.StartTime,
		req.EndTime,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to create election",
			Code:    http.StatusInternalServerError,
			Details: err.Error(),
		})
		return
	}

	// Store authority keys (in production, these should be securely stored)
	h.authorityKeys[election.ID] = authorityKeys

	c.JSON(http.StatusCreated, models.ElectionResponse{
		Election: election,
		Message:  "Election created successfully",
	})
}

// GetElection handles GET /api/elections/:id
func (h *Handler) GetElection(c *gin.Context) {
	id := c.Param("id")

	election, err := h.electionService.GetElection(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Election not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, election)
}

// ListElections handles GET /api/elections
func (h *Handler) ListElections(c *gin.Context) {
	elections, err := h.electionService.ListElections()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to list elections",
			Code:    http.StatusInternalServerError,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, elections)
}

// RegisterVoter handles POST /api/elections/:id/register
func (h *Handler) RegisterVoter(c *gin.Context) {
	electionID := c.Param("id")

	var req models.RegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	// Deserialize public key
	publicKey, err := crypto.DeserializePoint(req.PublicKey)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid public key",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	voter, err := h.electionService.RegisterVoter(electionID, publicKey)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Failed to register voter",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, voter)
}

// CastVote handles POST /api/elections/:id/vote
func (h *Handler) CastVote(c *gin.Context) {
	electionID := c.Param("id")

	var req models.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	vote, err := h.votingService.CastVote(electionID, req.VoterID, req.CandidateIndex)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Failed to cast vote",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.VoteResponse{
		Vote:    vote,
		Message: "Vote cast successfully",
	})
}

// ComputeTally handles POST /api/elections/:id/tally
func (h *Handler) ComputeTally(c *gin.Context) {
	electionID := c.Param("id")

	// Get authority keys
	authorityKeys, ok := h.authorityKeys[electionID]
	if !ok {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error:   "Authority keys not found",
			Code:    http.StatusForbidden,
			Details: "Only the election authority can compute the tally",
		})
		return
	}

	tally, err := h.tallyService.ComputeTally(electionID, authorityKeys)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Failed to compute tally",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.TallyResponse{
		Tally:   tally,
		Message: "Tally computed successfully",
	})
}

// GetResults handles GET /api/elections/:id/results
func (h *Handler) GetResults(c *gin.Context) {
	electionID := c.Param("id")

	election, err := h.electionService.GetElection(electionID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Election not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	if election.Status != "tallied" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Election has not been tallied yet",
			Code:  http.StatusBadRequest,
		})
		return
	}

	tally, err := h.tallyService.GetTally(electionID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Tally not found",
			Code:  http.StatusNotFound,
		})
		return
	}

	c.JSON(http.StatusOK, tally)
}

// VerifyElection handles GET /api/elections/:id/verify
func (h *Handler) VerifyElection(c *gin.Context) {
	electionID := c.Param("id")

	valid, err := h.tallyService.VerifyTally(electionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Failed to verify election",
			Code:    http.StatusBadRequest,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":       valid,
		"election_id": electionID,
		"message":     "Election verification completed",
	})
}

// HealthCheck handles GET /api/health
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now(),
	})
}
