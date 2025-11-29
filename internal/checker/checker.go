package checker

import (
	"link-checker/internal/models"
	"net/http"
	"sync"
)


func CheckLinks(links []string, wg *sync.WaitGroup) []models.CheckLinkResult {
	linksResults := make([]models.CheckLinkResult, len(links))
	for i, url := range links {
		wg.Add(1)
		go func (indx int, u string)  {
			  status := checkLink("https://"+u)
			linksResults[indx] = models.CheckLinkResult{Url: u, Status: status}
		wg.Done()
		}(i, url)
	}
	wg.Wait()
	return linksResults
}

func checkLink(url string) string {
	resp, err := http.Get(url)
	if err != nil {
		return "not available"
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available"
	}

	return "not available"
}