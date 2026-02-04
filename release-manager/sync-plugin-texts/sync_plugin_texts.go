package sync_plugin_texts

import "net/http"

func SyncPluginTexts(accUrl, prodUrl, username, password, optionName string) string {
	// 1. Fetch from ACC
	req, _ := http.NewRequest("GET", accUrl+"/wp-json/wp/v2/settings", nil) // Or your plugin's endpoint
	req.SetBasicAuth(username, password)

	client := &http.Client{}
	resp, _ := client.Do(req)
	defer resp.Body.Close()

	// 2. Send to PROD
	reqProd, _ := http.NewRequest("POST", prodUrl+"/wp-json/wp/v2/settings", resp.Body)
	reqProd.SetBasicAuth(username, password)
	reqProd.Header.Set("Content-Type", "application/json")

	respProd, err := client.Do(reqProd)
	if err != nil || respProd.StatusCode != 200 {
		return "Failed to sync to Production"
	}
	return "Successfully synced texts!"
}
