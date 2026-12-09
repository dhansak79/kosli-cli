package azure

import (
	"context"
	"fmt"
	"io"
	"os"

	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
	"github.com/kosli-dev/cli/internal/logger"
)

func (azureClient *AzureClient) GetDockerLogsForApp(appServiceName string, logger *logger.Logger) ([]byte, error) {
	appsClient := azureClient.AppServiceFactory.NewWebAppsClient()
	if azureClient.Credentials.DownloadLogsAsZip {
		return azureClient.downloadDockerLogsZip(appsClient, appServiceName, logger)
	}
	return azureClient.readDockerLogs(appsClient, appServiceName, logger)
}

func (azureClient *AzureClient) downloadDockerLogsZip(appsClient *armappservice.WebAppsClient, appServiceName string, logger *logger.Logger) ([]byte, error) {
	response, err := appsClient.GetContainerLogsZip(context.Background(), azureClient.Credentials.ResourceGroupName, appServiceName, nil)
	if err != nil {
		return nil, err
	}
	logger.Debug("Got logs for app service: %s", appServiceName)
	if response.Body != nil {
		defer func() {
			if err := response.Body.Close(); err != nil {
				logger.Warn("failed to close response body: %v", err)
			}
		}()
	}
	logger.Debug("Reading logs for app service: %s", appServiceName)
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	zipFileName := fmt.Sprintf("%s-logs.zip", appServiceName)
	// TODO: write body to a file
	logger.Debug("Writing logs for app service: %s to file: %s", appServiceName, zipFileName)
	err = os.WriteFile("zipFileName", body, 0o644)
	if err != nil {
		return nil, err
	}
	// TODO: read zip file and return logs
	return nil, nil
}

func (azureClient *AzureClient) readDockerLogs(appsClient *armappservice.WebAppsClient, appServiceName string, logger *logger.Logger) ([]byte, error) {
	response, err := appsClient.GetWebSiteContainerLogs(context.Background(), azureClient.Credentials.ResourceGroupName, appServiceName, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			logger.Warn("failed to close response body: %v", err)
		}
	}()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}
