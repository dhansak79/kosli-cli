package azure

import (
	"context"
	"fmt"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
	"github.com/kosli-dev/cli/internal/filters"
	"github.com/kosli-dev/cli/internal/logger"
	"golang.org/x/sync/errgroup"
)

// AppData represents the harvested Azure service app and function app data
type AppData struct {
	AppName       string            `json:"app_name"`
	AppKind       string            `json:"app_kind"`
	DigestsSource string            `json:"digests_source"`
	Digests       map[string]string `json:"digests"`
	StartedAt     int64             `json:"creationTimestamp"`
}

// AzureAppsRequest represents the PUT request body to be sent to Kosli from CLI
type AzureAppsRequest struct {
	Artifacts []*AppData `json:"artifacts"`
}

func (app *AppData) IsEmpty() bool {
	return app.AppName == "" && len(app.Digests) == 0 && app.StartedAt == 0
}

// GetAzureAppsData fingerprints the running apps in the resource group that
// filter includes. A nil filter includes every app.
func (staticCreds *AzureStaticCredentials) GetAzureAppsData(filter *filters.CompiledResourceFilter, logger *logger.Logger) ([]*AppData, error) {
	return staticCreds.getAzureAppsData(filter, nil, logger)
}

func (staticCreds *AzureStaticCredentials) getAzureAppsData(filter *filters.CompiledResourceFilter, transport policy.Transporter, logger *logger.Logger) ([]*AppData, error) {
	warnAboutDigestsSource(staticCreds.DigestsSource, logger)

	client, err := staticCreds.newAzureClient(transport)
	if err != nil {
		return nil, err
	}
	apps, err := client.GetAppsListForResourceGroup()
	if err != nil {
		return nil, err
	}
	logDiscoveredApps(apps, staticCreds.ResourceGroupName, logger)

	// Filter before fingerprinting so an excluded app cannot fail the run.
	apps, err = filterApps(apps, filter, logger)
	if err != nil {
		return nil, err
	}
	return client.fingerprintApps(apps, logger)
}

func logDiscoveredApps(apps []*armappservice.Site, resourceGroup string, logger *logger.Logger) {
	logger.Debug("found %d apps in the resource group %s", len(apps), resourceGroup)
	logger.Debug("Found apps:")
	for _, app := range apps {
		logger.Debug("  app Name=%s", *app.Name)
	}
}

func (azureClient *AzureClient) fingerprintApps(apps []*armappservice.Site, logger *logger.Logger) ([]*AppData, error) {
	group, ctx := errgroup.WithContext(context.Background())
	fingerprinted := make(chan *AppData, len(apps))
	for _, app := range apps {
		group.Go(func() error {
			if ctx.Err() != nil {
				return nil
			}
			return azureClient.fingerprintRunningApp(app, fingerprinted, logger)
		})
	}
	err := group.Wait()
	close(fingerprinted)
	if err != nil {
		return nil, err
	}

	appsData := []*AppData{}
	for app := range fingerprinted {
		appsData = append(appsData, app)
	}
	return appsData, nil
}

func (azureClient *AzureClient) fingerprintRunningApp(app *armappservice.Site, fingerprinted chan<- *AppData, logger *logger.Logger) error {
	if strings.ToLower(*app.Properties.State) != "running" {
		logger.Debug("app %s is not running, skipping from report", *app.Name)
		return nil
	}
	data, err := azureClient.NewAppData(app, logger)
	if err != nil {
		// Wrap here so every fingerprinting path names the app that failed.
		return fmt.Errorf("app [%s]: %w", *app.Name, err)
	}
	if !data.IsEmpty() {
		fingerprinted <- &data
	}
	return nil
}

// filterApps keeps the apps whose name filter includes, reading nothing but
// the name. A nil filter keeps every app.
func filterApps(apps []*armappservice.Site, filter *filters.CompiledResourceFilter, logger *logger.Logger) ([]*armappservice.Site, error) {
	if filter == nil {
		return apps, nil
	}
	kept := make([]*armappservice.Site, 0, len(apps))
	for _, app := range apps {
		included, err := filter.ShouldInclude(*app.Name)
		if err != nil {
			return nil, err
		}
		if !included {
			logger.Debug("app %s is filtered out, skipping from report", *app.Name)
			continue
		}
		kept = append(kept, app)
	}
	filter.WarnIfLeftOutAll(len(apps), len(kept), "apps in the resource group", logger)
	return kept, nil
}

func (azureClient *AzureClient) NewAppData(app *armappservice.Site, logger *logger.Logger) (AppData, error) {
	// LinuxFxVersion names a container image as "DOCKER|<reference>".
	linuxFxVersion := strings.Split(*app.Properties.SiteConfig.LinuxFxVersion, "|")
	if len(linuxFxVersion) == 2 && linuxFxVersion[0] == "DOCKER" {
		return azureClient.fingerprintDockerService(app, logger, linuxFxVersion[1])
	}
	return azureClient.fingerprintZipService(app, logger)
}
