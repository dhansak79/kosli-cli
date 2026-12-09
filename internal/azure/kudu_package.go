package azure

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	armappservice "github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v2"
	"github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/server"
)

func (azureClient *AzureClient) fingerprintZipService(app *armappservice.Site, logger *logger.Logger) (AppData, error) {
	host, err := azureClient.trustedKuduHost(app)
	if err != nil {
		return AppData{}, err
	}
	token, err := azureClient.kuduToken(context.Background())
	if err != nil {
		return AppData{}, err
	}
	// download package
	tmpDir, err := os.MkdirTemp("", "*")
	if err != nil {
		return AppData{}, err
	}
	defer func() {
		if err := os.RemoveAll(tmpDir); err != nil {
			logger.Warn("failed to remove temp dir %s: %v", tmpDir, err)
		}
	}()

	packagePath := filepath.Join(tmpDir, *app.Name+".zip")
	err = azureClient.downloadAppPackage(*app.Name, host, token, packagePath)
	if err == ErrAppUnavailable {
		logger.Debug("app %s is unavailable (503), skipping", *app.Name)
		return AppData{}, nil
	}
	if err != nil {
		return AppData{}, err
	}

	// unzip the downloaded package
	destDir := filepath.Join(tmpDir, "extracted")
	err = unzip(packagePath, destDir, logger)
	if err != nil {
		return AppData{}, fmt.Errorf("failed to unzip the downloaded package: %w", err)
	}

	return fingerprintAppTree(app, destDir, logger)
}

func fingerprintAppTree(app *armappservice.Site, destDir string, logger *logger.Logger) (AppData, error) {
	ps := &server.PathsSpec{
		Version: 1,
		Artifacts: map[string]server.ArtifactPathSpec{
			*app.Name: {
				Path: destDir,
			},
		},
	}

	artifacts, err := server.CreatePathsArtifactsData(ps, logger)
	if err != nil {
		return AppData{}, err
	}

	return AppData{AppName: *app.Name, AppKind: *app.Kind, DigestsSource: "kosli-cli", Digests: artifacts[0].Digests}, nil
}
