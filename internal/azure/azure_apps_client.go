package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/containers/azcontainerregistry"
	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
	"github.com/kosli-dev/cli/internal/logger"
)

type AzureStaticCredentials struct {
	TenantId          string
	ClientId          string
	ClientSecret      string
	SubscriptionId    string
	ResourceGroupName string
	DownloadLogsAsZip bool
	DigestsSource     string
	// Cloud is "public", "china" or "usgov"; empty means "public".
	Cloud string
	// AuthorityHost and ResourceManagerURL replace the cloud's endpoints when
	// set, for a stand-in or a private cloud.
	AuthorityHost      string
	ResourceManagerURL string
}

type AzureClient struct {
	Credentials       AzureStaticCredentials
	AppServiceFactory *armappservice.ClientFactory
	// acrClientOptions is nil in production. Tests set it so the ACR arm can be
	// driven against a fake registry without package-level state.
	acrClientOptions *azcontainerregistry.ClientOptions
	// dockerLogsForApp is a test seam; nil falls back to GetDockerLogsForApp.
	dockerLogsForApp func(appServiceName string, logger *logger.Logger) ([]byte, error)
	credential       azcore.TokenCredential
	cloud            cloud.Configuration
	// transport carries the Kudu download as well as the SDK's requests; nil
	// means http.DefaultClient.
	transport policy.Transporter
}

func (staticCreds *AzureStaticCredentials) NewAzureClient() (*AzureClient, error) {
	return staticCreds.newAzureClient(nil)
}

// newAzureClient sends every Azure request through transport, which is nil in
// production and lets a test point the client at a stand-in.
func (staticCreds *AzureStaticCredentials) newAzureClient(transport policy.Transporter) (*AzureClient, error) {
	cfg, err := staticCreds.CloudConfiguration()
	if err != nil {
		return nil, err
	}

	credentials, err := staticCreds.newCredential(cfg, transport)
	if err != nil {
		return nil, err
	}

	// Docs: https://github.com/Azure/azure-sdk-for-go/blob/main/sdk/resourcemanager/appservice/armappservice/README.md
	appserviceFactory, err := armappservice.NewClientFactory(staticCreds.SubscriptionId, credentials,
		&arm.ClientOptions{ClientOptions: clientOptions(cfg, transport)})
	if err != nil {
		return nil, err
	}

	azureClient := &AzureClient{
		Credentials:       *staticCreds,
		AppServiceFactory: appserviceFactory,
		credential:        credentials,
		cloud:             cfg,
		transport:         transport,
	}
	azureClient.dockerLogsForApp = azureClient.GetDockerLogsForApp
	return azureClient, nil
}

func (azureClient *AzureClient) GetAppsListForResourceGroup() ([]*armappservice.Site, error) {
	webAppsClient := azureClient.AppServiceFactory.NewWebAppsClient()

	ctx := context.Background()
	appsPager := webAppsClient.NewListByResourceGroupPager(azureClient.Credentials.ResourceGroupName, nil)

	var appsInfo []*armappservice.Site
	for appsPager.More() {
		response, err := appsPager.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		appsInfo = append(appsInfo, response.Value...)
	}
	return appsInfo, nil
}
