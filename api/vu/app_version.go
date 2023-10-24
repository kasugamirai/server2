package vu

import (
	"context"
	ogent "freefrom.space/nobot/ogent/vp"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
	"os"
)

type Versions struct {
	Android string `yaml:"android"`
	IOS     string `yaml:"ios"`
}

type AppConfig struct {
	Latest Versions `yaml:"latest"`
}

func readFileContent(filepath string) ([]byte, error) {
	return os.ReadFile(filepath)
}

func parseYAML(data []byte) (AppConfig, error) {
	var config AppConfig
	err := yaml.Unmarshal(data, &config)
	return config, err
}

func getAppVersions(config AppConfig) (string, string, error) {
	return config.Latest.Android, config.Latest.IOS, nil
}

func writeToFile(filepath string, data []byte) error {
	return os.WriteFile(filepath, data, 0644)
}

func updateYAML(data AppConfig) ([]byte, error) {
	return yaml.Marshal(&data)
}

func GetAppVersionsFromYAML(ctx context.Context, filepath string) (*ogent.GetLatestAppVersionsOK, error) {
	data, err := readFileContent(filepath)
	if err != nil {
		return nil, err
	}

	config, err := parseYAML(data)
	if err != nil {
		return nil, err
	}

	androidVersion, iosVersion, err := getAppVersions(config)
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("android_version", androidVersion).
		Str("ios_version", iosVersion).
		Msg("Fetched latest app versions from YAML")

	return &ogent.GetLatestAppVersionsOK{
		AndroidVersion: androidVersion,
		IosVersion:     iosVersion,
	}, nil
}

func UpdateAppVersionsToYAML(ctx context.Context, filepath string, newAndroidVersion string, newIOSVersion string) (*ogent.UpdateAppVersionsOK, error) {
	data, err := readFileContent(filepath)
	if err != nil {
		return nil, err
	}

	config, err := parseYAML(data)
	if err != nil {
		return nil, err
	}

	config.Latest.Android = newAndroidVersion
	config.Latest.IOS = newIOSVersion

	updatedYAMLData, err := updateYAML(config)
	if err != nil {
		return nil, err
	}

	err = writeToFile(filepath, updatedYAMLData)
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("new_android_version", newAndroidVersion).
		Str("new_ios_version", newIOSVersion).
		Msg("Updated app versions in YAML")

	return &ogent.UpdateAppVersionsOK{
		Ok: true,
	}, nil
}
