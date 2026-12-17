package test_util

import (
	"log"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/imroc/req/v3"
	"github.com/seatsio/seatsio-go/v13/shared"
	"golang.org/x/net/context"
)

var client = req.C()

var BaseUrl = BaseURL()

func BaseURL() string {
	u := os.Getenv("API_URL")
	if u == "" {
		return "http://localhost:9001"
	}
	return u
}

func HttpbinURL() string {
	u := os.Getenv("HTTPBIN_URL")
	if u == "" {
		return "https://httpbingo.org"
	}
	return u
}

type User struct {
	SecretKey string `json:"secretKey"`
}

type Workspace struct {
	Key       string `json:"key"`
	SecretKey string `json:"secretKey"`
}

type TestCompany struct {
	Admin     User      `json:"admin"`
	Workspace Workspace `json:"workspace"`
}

func CreateTestCompany(t *testing.T) *TestCompany {
	return createTestCompany(t, map[string]any{})
}

func CreateTestCompanyWithPriceModifiersEnabled(t *testing.T) *TestCompany {
	return createTestCompany(t, map[string]any{"priceModifiersEnabled": true})
}

func CreateTestCompanyWithIdempotencyEnabled(t *testing.T) *TestCompany {
	return createTestCompany(t, map[string]any{"idempotencyEnabled": true})
}

func createTestCompany(t *testing.T, params map[string]any) *TestCompany {
	var testCompany TestCompany
	result, err := req.C().
		SetBaseURL(BaseURL()).
		SetCommonBasicAuth(SystemApiSecret(), "").
		R().
		SetBody(params).
		SetSuccessResult(&testCompany).
		Post("/system/private/create-test-company")
	_, e := shared.AssertOk(result, err, &testCompany)
	if e != nil {
		t.Fatalf("unable to create test company: #{err}")
	}
	return &testCompany
}

func CreateTestChart(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChart.json")
}

func CreateTestChartWithTables(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChartWithTables.json")
}

func CreateTestChartWithSections(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChartWithSections.json")
}

func CreateTestChartWithFloors(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChartWithFloors.json")
}

func CreateTestChartWithZones(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChartWithZones.json")
}

func CreateTestChartWithErrors(t *testing.T, secretKey string) string {
	return createTestChart(t, secretKey, "sampleChartWithErrors.json")
}

func createTestChart(t *testing.T, secretKey string, fileName string) string {
	chartJson, err := os.ReadFile("../test_util/charts/" + fileName)
	if err != nil {
		log.Fatalf("unable to read file: %v", err)
	}
	chartKey := uuid.New().String()
	result, err := shared.ApiClient(secretKey, BaseURL()).R().
		SetBody(string(chartJson)).
		Post(BaseURL() + "/system/public/charts/" + chartKey)
	if err != nil {
		t.Fatalf("unable to create test chart: %v", err)
	}
	if result.IsErrorState() {
		t.Fatalf("unable to create test chart: %v", result.String())
	}
	return chartKey
}

func UsageReportingTestsApiUrl() string {
	return os.Getenv("USAGE_REPORTING_TESTS_API_URL")
}

func UsageReportingTestsSecretKey() string {
	return os.Getenv("USAGE_REPORTING_TESTS_SECRET_KEY")
}

func AssertUsageReportingTestsConfigured(t *testing.T) {
	if UsageReportingTestsApiUrl() == "" || UsageReportingTestsSecretKey() == "" {
		t.Skip("USAGE_REPORTING_TESTS_API_URL and/or USAGE_REPORTING_TESTS_SECRET_KEY environment variable not set, skipping test")
	}
}

func SystemApiSecret() string {
	secret := os.Getenv("CORE_V2_API_SECRET")
	if secret == "" {
		return "superSecretSystemApi"
	}
	return secret
}

func RequestContext() context.Context {
	return context.Background()
}
