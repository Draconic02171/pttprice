package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Structs for the outer SOAP XML envelope
type Envelope struct {
	Body Body `xml:"Body"`
}

type Body struct {
	CurrentOilPriceResponse CurrentOilPriceResponse `xml:"CurrentOilPriceResponse"`
}

type CurrentOilPriceResponse struct {
	CurrentOilPriceResult string `xml:"CurrentOilPriceResult"`
}

// Structs for the inner PTT Data Source XML (<PTTOR_DS>)
type PttorDs struct {
	XMLName xml.Name `xml:"PTTOR_DS"`
	Fuels   []Fuel   `xml:"FUEL"` // FIXED: Changed target from DataAccess to FUEL
}

type Fuel struct {
	PriceDate string `xml:"PRICE_DATE"` // Added support to optional date strings
	Product   string `xml:"PRODUCT"`
	Price     string `xml:"PRICE"`
}

func main() {
	url := "https://orapiweb.pttor.com/oilservice/OilPrice.asmx"

	// The SOAP payload required by PTT
	payload := []byte(`<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" 
               xmlns:xsd="http://www.w3.org/2001/XMLSchema" 
               xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <CurrentOilPrice xmlns="http://www.pttor.com">
      <Language>en</Language>
    </CurrentOilPrice>
  </soap:Body>
</soap:Envelope>`)

	// Create the HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		os.Exit(1)
	}

	// Set required headers for PTT SOAP endpoint
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", `"http://www.pttor.com/CurrentOilPrice"`)

	// Execute request with a 10-second timeout
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	// 1. Unmarshal the outer SOAP Envelope
	var soapEnv Envelope
	err = xml.Unmarshal(body, &soapEnv)
	if err != nil {
		fmt.Printf("Error parsing SOAP XML: %v\n", err)
		os.Exit(1)
	}

	innerXML := soapEnv.Body.CurrentOilPriceResponse.CurrentOilPriceResult
	if innerXML == "" {
		fmt.Println("Error: No data found in the PTT response.")
		os.Exit(1)
	}

	// 2. Unmarshal the inner embedded XML string directly
	var pttData PttorDs
	err = xml.Unmarshal([]byte(innerXML), &pttData)
	if err != nil {
		fmt.Printf("Error parsing inner PTT XML: %v\n", err)
		os.Exit(1)
	}

	// Guard against API schema changes
	if len(pttData.Fuels) == 0 {
		fmt.Println("Warning: No oil products could be parsed. The XML structure might have changed.")
		fmt.Println("Raw inner XML response:")
		fmt.Println(innerXML)
		os.Exit(1)
	}

	// Print the result in a clean table
	fmt.Printf("%-30s | %-13s\n", "OilType", "Price (THB/L)")
	fmt.Println("───────────────────────────────────────────────")

	for _, item := range pttData.Fuels {
		// PTT's API occasionally returns empty legacy records; skip them
		if item.Product != "" && item.Price != "" {
			fmt.Printf("%-30s │ %13s\n", item.Product, item.Price)
		}
	}
}  

 