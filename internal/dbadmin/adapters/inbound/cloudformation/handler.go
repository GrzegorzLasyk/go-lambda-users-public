package cloudformation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aws/smithy-go"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GrzegorzLasyk/go-lambda-users/internal/dbadmin/ports/inbound"
)

const (
	requestCreate = "Create"
	requestUpdate = "Update"
	requestDelete = "Delete"

	statusSuccess = "SUCCESS"
	statusFailed  = "FAILED"
)

type Event struct {
	RequestType        string                     `json:"RequestType"`
	ResponseURL        string                     `json:"ResponseURL"`
	StackID            string                     `json:"StackId"`
	RequestID          string                     `json:"RequestId"`
	LogicalResourceID  string                     `json:"LogicalResourceId"`
	PhysicalResourceID string                     `json:"PhysicalResourceId"`
	ResourceProperties map[string]json.RawMessage `json:"ResourceProperties"`
}

type response struct {
	Status             string         `json:"Status"`
	Reason             string         `json:"Reason"`
	PhysicalResourceID string         `json:"PhysicalResourceId"`
	StackID            string         `json:"StackId"`
	RequestID          string         `json:"RequestId"`
	LogicalResourceID  string         `json:"LogicalResourceId"`
	NoEcho             bool           `json:"NoEcho"`
	Data               map[string]any `json:"Data"`
}

type Handler struct {
	useCase inbound.InitializeDatabase
	client  *http.Client
}

func NewHandler(useCase inbound.InitializeDatabase) (*Handler, error) {
	if useCase == nil {
		return nil, errors.New("initialize database use case is required")
	}

	return &Handler{
		useCase: useCase,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

// Handle processes CloudFormation custom resource events.
//
// Every valid event must receive an HTTP PUT response at ResponseURL.
// Returning from Lambda alone does not complete the operation.
func (h *Handler) Handle(ctx context.Context, event Event) error {
	if h == nil || h.useCase == nil || h.client == nil {
		return errors.New("CloudFormation handler is not configured")
	}

	if event.ResponseURL == "" ||
		event.StackID == "" ||
		event.RequestID == "" ||
		event.LogicalResourceID == "" {
		return errors.New("incomplete CloudFormation event")
	}

	log.Printf(
		"INFO database initialization event received: request_type=%s request_id=%s logical_resource=%s",
		event.RequestType,
		event.RequestID,
		event.LogicalResourceID,
	)

	physicalID := event.PhysicalResourceID
	if physicalID == "" {
		physicalID = stablePhysicalID(event)
	}

	result := response{
		Status:             statusSuccess,
		Reason:             "Database operation completed",
		PhysicalResourceID: physicalID,
		StackID:            event.StackID,
		RequestID:          event.RequestID,
		LogicalResourceID:  event.LogicalResourceID,
		NoEcho:             false,
		Data:               map[string]any{},
	}

	var operationErr error

	switch event.RequestType {
	case requestCreate, requestUpdate:
		var request inbound.InitializeDatabaseRequest

		request, operationErr = parseRequest(event.ResourceProperties)
		if operationErr != nil {
			// Property-validation errors contain property names,
			// not submitted values or secret contents.
			log.Printf(
				"ERROR database initialization properties invalid: request_id=%s error=%v",
				event.RequestID,
				operationErr,
			)
			break
		}

		log.Printf(
			"INFO database initialization started: request_type=%s request_id=%s",
			event.RequestType,
			event.RequestID,
		)

		operationErr = h.useCase.Initialize(ctx, request)
		if operationErr != nil {
			// Never log the raw error without reviewing it:
			// database errors may contain SQL or credentials.
			log.Printf(
				"ERROR database initialization failed: request_id=%s diagnostic=%s",
				event.RequestID,
				safeDiagnostic(operationErr),
			)
			break
		}

		log.Printf(
			"INFO database initialization completed: request_id=%s",
			event.RequestID,
		)

	case requestDelete:
		// RDS and Secrets Manager are managed by CloudFormation.
		// Never execute DROP DATABASE, DROP ROLE or DROP TABLE.
		log.Printf(
			"INFO database initialization delete event acknowledged: request_id=%s",
			event.RequestID,
		)

	default:
		operationErr = errors.New("unsupported CloudFormation request type")
		log.Printf(
			"ERROR unsupported CloudFormation request type: request_id=%s",
			event.RequestID,
		)
	}

	if operationErr != nil {
		result.Status = statusFailed

		// Do not expose credentials, SQL statements or
		// raw driver errors in CloudFormation stack events.
		result.Reason = "Database initialization failed; check Lambda logs"
	}

	// Use a separate, bounded context so that a failed or
	// cancelled database operation can still report its result.
	//
	// This does not extend the Lambda invocation deadline.
	responseCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := h.sendResponse(
		responseCtx,
		event.ResponseURL,
		result,
	); err != nil {
		log.Printf(
			"ERROR CloudFormation response delivery failed: request_id=%s diagnostic=%s",
			event.RequestID,
			safeDiagnostic(err),
		)

		return fmt.Errorf("send CloudFormation response: %w", err)
	}

	log.Printf(
		"INFO CloudFormation response delivered: request_id=%s status=%s",
		event.RequestID,
		result.Status,
	)

	// FAILED was already reported directly to CloudFormation.
	return nil
}

// safeDiagnostic returns diagnostic metadata without printing
// raw error messages, SQL statements or secret values.
func safeDiagnostic(err error) string {
	if err == nil {
		return "none"
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return "category=timeout"
	}

	if errors.Is(err, context.Canceled) {
		return "category=cancelled"
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf(
			"category=aws_api code=%q",
			apiErr.ErrorCode(),
		)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return fmt.Sprintf(
			"category=postgres sqlstate=%q",
			pgErr.Code,
		)
	}

	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return "category=tls_certificate_verification"
	}

	var unknownCA x509.UnknownAuthorityError
	if errors.As(err, &unknownCA) {
		return "category=tls_unknown_authority"
	}

	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return "category=tls_hostname"
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return fmt.Sprintf(
			"category=dns timeout=%t temporary=%t",
			dnsErr.IsTimeout,
			dnsErr.IsTemporary,
		)
	}

	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return fmt.Sprintf(
			"category=network operation=%q protocol=%q",
			opErr.Op,
			opErr.Net,
		)
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return fmt.Sprintf(
			"category=network timeout=%t",
			netErr.Timeout(),
		)
	}

	// Print the type of the deepest error, but not Error().
	// This provides a clue without accidentally logging secrets.
	root := err
	for depth := 0; depth < 20; depth++ {
		next := errors.Unwrap(root)
		if next == nil {
			break
		}

		root = next
	}

	return fmt.Sprintf(
		"category=unclassified root_type=%T",
		root,
	)
}

func parseRequest(
	properties map[string]json.RawMessage,
) (inbound.InitializeDatabaseRequest, error) {
	host, err := requiredString(properties, "DatabaseHost")
	if err != nil {
		return inbound.InitializeDatabaseRequest{}, err
	}

	portText, err := requiredStringOrNumber(
		properties,
		"DatabasePort",
	)
	if err != nil {
		return inbound.InitializeDatabaseRequest{}, err
	}

	portValue, err := strconv.ParseUint(portText, 10, 16)
	if err != nil || portValue == 0 {
		return inbound.InitializeDatabaseRequest{},
			errors.New("invalid DatabasePort property")
	}

	name, err := requiredString(properties, "DatabaseName")
	if err != nil {
		return inbound.InitializeDatabaseRequest{}, err
	}

	masterARN, err := requiredString(
		properties,
		"MasterSecretARN",
	)
	if err != nil {
		return inbound.InitializeDatabaseRequest{}, err
	}

	appARN, err := requiredString(
		properties,
		"AppSecretARN",
	)
	if err != nil {
		return inbound.InitializeDatabaseRequest{}, err
	}

	return inbound.InitializeDatabaseRequest{
		DatabaseHost:    host,
		DatabasePort:    uint16(portValue),
		DatabaseName:    name,
		MasterSecretARN: masterARN,
		AppSecretARN:    appARN,
	}, nil
}

func requiredString(
	properties map[string]json.RawMessage,
	name string,
) (string, error) {
	raw, exists := properties[name]
	if !exists {
		return "", fmt.Errorf("missing %s property", name)
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("invalid %s property", name)
	}

	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("empty %s property", name)
	}

	return value, nil
}

func requiredStringOrNumber(
	properties map[string]json.RawMessage,
	name string,
) (string, error) {
	raw, exists := properties[name]
	if !exists {
		return "", fmt.Errorf("missing %s property", name)
	}

	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return value, nil
	}

	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return "", fmt.Errorf("invalid %s property", name)
	}

	return number.String(), nil
}

func (h *Handler) sendResponse(
	ctx context.Context,
	responseURL string,
	result response,
) error {
	payload, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal response: %w", err)
	}

	if len(payload) > 4096 {
		return errors.New("CloudFormation response exceeds 4096 bytes")
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		responseURL,
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("create response request: %w", err)
	}

	request.Header.Set("Content-Type", "")

	httpResponse, err := h.client.Do(request)
	if err != nil {
		return fmt.Errorf("send response request: %w", err)
	}
	defer httpResponse.Body.Close()

	if _, err := io.Copy(io.Discard, httpResponse.Body); err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if httpResponse.StatusCode < 200 ||
		httpResponse.StatusCode >= 300 {
		return fmt.Errorf(
			"CloudFormation response returned HTTP %d",
			httpResponse.StatusCode,
		)
	}

	return nil
}

func stablePhysicalID(event Event) string {
	value := event.StackID + "/" + event.LogicalResourceID
	hash := sha256.Sum256([]byte(value))

	return "go-users-db-init-" + hex.EncodeToString(hash[:12])
}
