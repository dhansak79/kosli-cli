package azure

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
)

// These are for handling temporary 503 errors so that they do not fail the whole command
var ErrAppUnavailable = errors.New("app is unavailable (503)")

// kuduToken is a token Kudu accepts in the chosen cloud.
func (azureClient *AzureClient) kuduToken(ctx context.Context) (string, error) {
	resource, ok := kuduResources[azureClient.Credentials.cloudName()]
	if !ok {
		return "", fmt.Errorf("no Kudu token resource is known for Azure cloud [%s]", azureClient.Credentials.cloudName())
	}
	// A resource's trailing slash is kept, so the token's audience is that
	// resource exactly.
	token, err := azureClient.credential.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{resource + "/.default"},
	})
	if err != nil {
		return "", err
	}
	return token.Token, nil
}

// kuduHost is the site's Kudu (SCM) host name, which differs per cloud.
func kuduHost(app *armappservice.Site) (string, error) {
	if app.Properties != nil {
		if host := repositoryHost(app.Properties.HostNameSSLStates); host != "" {
			return host, nil
		}
	}
	return "", fmt.Errorf("app [%s] lists no Repository host name, so its deployed package cannot be downloaded from Kudu", *app.Name)
}

func repositoryHost(states []*armappservice.HostNameSSLState) string {
	for _, state := range states {
		if name := repositoryHostName(state); name != "" {
			return name
		}
	}
	return ""
}

func repositoryHostName(state *armappservice.HostNameSSLState) string {
	if state == nil || state.HostType == nil {
		return ""
	}
	if *state.HostType != armappservice.HostTypeRepository || state.Name == nil {
		return ""
	}
	return *state.Name
}

// trustedKuduHost is the site's Kudu host, which the bearer token is sent to.
// The site list comes from Azure unless --azure-resource-manager-url replaces
// it, so the host must then be the app's own SCM host in the cloud.
func (azureClient *AzureClient) trustedKuduHost(app *armappservice.Site) (string, error) {
	host, err := kuduHost(app)
	if err != nil {
		return "", err
	}
	if azureClient.Credentials.ResourceManagerURL != "" {
		return host, nil
	}
	if err := checkKuduHost(azureClient.Credentials.cloudName(), *app.Name, host); err != nil {
		return "", err
	}
	return host, nil
}

// downloadAppPackage downloads the zip package of a non-docker web app
func (azureClient *AzureClient) downloadAppPackage(appName, host, bearerToken, destination string) error {
	kuduZipURL := (&url.URL{Scheme: "https", Host: host, Path: "/api/zip/site/wwwroot/"}).String()
	req, err := http.NewRequest("GET", kuduZipURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	var client policy.Transporter = http.DefaultClient
	if azureClient.transport != nil {
		client = azureClient.transport
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// Log warning for cleanup error
			fmt.Printf("warning: failed to close response body: %v\n", err)
		}
	}()
	if resp.StatusCode == http.StatusServiceUnavailable {
		return ErrAppUnavailable
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download package for app [%s]: %s", appName, resp.Status)
	}

	return writeAppPackage(destination, resp.Body)
}

func writeAppPackage(destination string, body io.Reader) error {
	out, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer func() {
		if err := out.Close(); err != nil {
			// Log warning for cleanup error
			fmt.Printf("warning: failed to close file %s: %v\n", destination, err)
		}
	}()

	_, err = io.Copy(out, body)
	return err
}
