package services

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ScraperService struct{}

func NewScraperService() *ScraperService {
	return &ScraperService{}
}

type PEPVerificationResult struct {
	Success      bool                   `json:"success"`
	RecordsFound int                    `json:"records_found"`
	Data         []ScrapedPEPRecord     `json:"data"`
	UpdatedFields map[string]interface{} `json:"updated_fields"`
}

type ScrapedPEPRecord struct {
	Name            string `json:"name"`
	Position        string `json:"position"`
	Organization    string `json:"organization"`
	DeclarationYear string `json:"declaration_year"`
	AIDNumber       string `json:"aid_number"`
}

func (s *ScraperService) VerifyPEPWithXacxom(pepID uuid.UUID, pepService *PEPService) (*PEPVerificationResult, error) {
	pep, err := pepService.GetPEP(pepID)
	if err != nil {
		return nil, fmt.Errorf("PEP not found: %w", err)
	}

	// Parse name - handle format "Name (Original Script)" or just "Name"
	nameParts := strings.Split(pep.Name, "(")
	cyrillicNamePart := strings.TrimSpace(nameParts[0])
	
	nameWords := strings.Fields(cyrillicNamePart)
	if len(nameWords) < 2 {
		return nil, fmt.Errorf("name '%s' does not seem to be in the 'Patronymic GivenName' format", pep.Name)
	}

	searchURL := os.Getenv("XACXOM_SEARCH_URL")
	if searchURL == "" {
		searchURL = "https://xacxom.iaac.mn/xacxom/search"
	}

	// Build search parameters
	lastName := nameWords[0]
	firstName := strings.Join(nameWords[1:], " ")

	// Make HTTP request (simplified - in production use proper HTTP client)
	// This is a placeholder - actual implementation would use http.Client
	scrapedData, err := s.scrapeXacxomPage(searchURL, lastName, firstName)
	if err != nil {
		return nil, fmt.Errorf("failed to scrape: %w", err)
	}

	if len(scrapedData) == 0 {
		return &PEPVerificationResult{
			Success:      false,
			RecordsFound: 0,
			Data:         []ScrapedPEPRecord{},
		}, nil
	}

	// Update PEP record with scraped data
	updateVals := make(map[string]interface{})
	now := time.Now()
	updateVals["last_checked"] = now
	updateVals["edd_last_review"] = now.Format("2006-01-02")

	// Calculate min/max years
	var declarationYears []int
	for _, record := range scrapedData {
		if year, err := strconv.Atoi(record.DeclarationYear); err == nil {
			declarationYears = append(declarationYears, year)
		}
	}

	if len(declarationYears) > 0 {
		minYear := declarationYears[0]
		maxYear := declarationYears[0]
		for _, year := range declarationYears {
			if year < minYear {
				minYear = year
			}
			if year > maxYear {
				maxYear = year
			}
		}
		updateVals["start_date"] = strconv.Itoa(minYear)
		updateVals["end_date"] = strconv.Itoa(maxYear)
	}

	// Get most recent position
	if len(scrapedData) > 0 {
		latest := scrapedData[0]
		for _, record := range scrapedData {
			if record.DeclarationYear > latest.DeclarationYear {
				latest = record
			}
		}
		if latest.Position != "" {
			updateVals["last_position"] = latest.Position
			if pep.CustomPosition == nil || *pep.CustomPosition == "" {
				updateVals["custom_position"] = latest.Position
			}
		}
	}

	// Build notes summary
	notesLines := []string{
		"\n--- Official Source Verification (xacxom.iaac.mn) ---",
		fmt.Sprintf("Verification Date: %s", now.Format("2006-01-02")),
		fmt.Sprintf("Found %d declaration(s) for '%s':", len(scrapedData), pep.Name),
	}
	for _, record := range scrapedData {
		notesLines = append(notesLines, fmt.Sprintf(
			"- Year: %s, Position: %s, Organization: %s",
			record.DeclarationYear, record.Position, record.Organization,
		))
	}

	existingNotes := ""
	if pep.Notes != nil {
		existingNotes = *pep.Notes + "\n"
	}
	updateVals["notes"] = existingNotes + strings.Join(notesLines, "\n")
	updateVals["source"] = "https://xacxom.iaac.mn"

	// Update PEP record (this would need to be implemented in the service)
	// For now, just return the result
	return &PEPVerificationResult{
		Success:      true,
		RecordsFound: len(scrapedData),
		Data:         scrapedData,
		UpdatedFields: updateVals,
	}, nil
}

func (s *ScraperService) scrapeXacxomPage(url, lastName, firstName string) ([]ScrapedPEPRecord, error) {
	// This is a placeholder - actual implementation would:
	// 1. Make HTTP GET request with params: last_name, first_name
	// 2. Parse HTML response with goquery
	// 3. Extract table data
	// 4. Return structured records

	// Example structure:
	// doc, err := goquery.NewDocumentFromReader(resp.Body)
	// if err != nil {
	//     return nil, err
	// }
	// 
	// var records []ScrapedPEPRecord
	// doc.Find("table.table tr").Each(func(i int, s *goquery.Selection) {
	//     if i == 0 { return } // Skip header
	//     cols := s.Find("td")
	//     if cols.Length() >= 5 {
	//         record := ScrapedPEPRecord{
	//             DeclarationYear: cols.Eq(2).Text(),
	//             // ... extract other fields
	//         }
	//         records = append(records, record)
	//     }
	// })

	return []ScrapedPEPRecord{}, nil
}


