package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// XMLSOAPFunction demonstrates SOAP/XML request generation
// Useful for testing legacy SOAP services or XML APIs

func GenerateRequest() (*http.Request, error) {
	// Generate dynamic SOAP envelope
	soapEnvelope := generateSOAPEnvelope()

	req, err := http.NewRequest("POST", "", bytes.NewBufferString(soapEnvelope))
	if err != nil {
		return nil, err
	}

	// Set SOAP-specific headers
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", "\"http://example.com/TestService/TestOperation\"")
	req.Header.Set("X-Test-Function", "xml-soap")
	req.Header.Set("User-Agent", "Go-Load-Tester-SOAP/1.0")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "xml_soap",
		"description": "SOAP/XML requests for legacy service testing",
		"method":      "POST",
		"contentType": "text/xml",
		"author":      "Go Load Tester",
		"version":     "1.0",
		"features": []string{
			"SOAP envelope generation",
			"XML payload creation",
			"Dynamic parameter values",
			"SOAP action headers",
		},
	}
}

// generateSOAPEnvelope creates a dynamic SOAP envelope with random data
func generateSOAPEnvelope() string {
	requestId := fmt.Sprintf("req_%d", time.Now().UnixNano())
	userId := rand.Intn(10000)
	timestamp := time.Now().Format(time.RFC3339)
	randomValue := rand.Float64() * 1000

	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
               xmlns:test="http://example.com/TestService">
    <soap:Header>
        <test:RequestHeader>
            <test:RequestId>%s</test:RequestId>
            <test:Timestamp>%s</test:Timestamp>
            <test:ClientId>go-load-tester</test:ClientId>
        </test:RequestHeader>
    </soap:Header>
    <soap:Body>
        <test:TestOperation>
            <test:Parameters>
                <test:UserId>%d</test:UserId>
                <test:Action>load_test</test:Action>
                <test:Data>
                    <test:Value>%.2f</test:Value>
                    <test:Category>%s</test:Category>
                    <test:Metadata>
                        <test:Source>go-load-tester</test:Source>
                        <test:Version>1.0</test:Version>
                    </test:Metadata>
                </test:Data>
            </test:Parameters>
        </test:TestOperation>
    </soap:Body>
</soap:Envelope>`, requestId, timestamp, userId, randomValue, selectRandomCategory())
}

// selectRandomCategory returns a random category for testing
func selectRandomCategory() string {
	categories := []string{
		"electronics",
		"software",
		"hardware",
		"services",
		"consulting",
	}
	return categories[rand.Intn(len(categories))]
}
