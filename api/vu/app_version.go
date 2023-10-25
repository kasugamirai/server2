package vu

import (
	"context"
	ogent "freefrom.space/nobot/ogent/vp"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
	"os"
)

const filepath = "appVersion.yaml"

type AppConfig struct {
	Latest Versions `yaml:"latest"`
}

type Versions struct {
	Android string `yaml:"android"`
	IOS     string `yaml:"ios"`
}

func readFileContent(filepath string) ([]byte, error) {
	return os.ReadFile(filepath)
}

func parseYAML(data []byte) (AppConfig, error) {
	var config AppConfig
	err := yaml.Unmarshal(data, &config)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while parsing YAML")
	}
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

func (p *ApiHandler) GetLatestAppVersions(ctx context.Context) (*ogent.GetLatestAppVersionsOK, error) {
	data, err := readFileContent(filepath)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while reading file")
		return nil, err
	}

	config, err := parseYAML(data)
	if err != nil {
		return nil, err
	}

	androidVersion, iosVersion, err := getAppVersions(config)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while getting app versions")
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

func (p *ApiHandler) UpdateAppVersions(ctx context.Context, req ogent.OptUpdateAppVersionsReq) (*ogent.UpdateAppVersionsOK, error) {
	data, err := readFileContent(filepath)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while reading file")
		return nil, err
	}

	config, err := parseYAML(data)
	if err != nil {
		return nil, err
	}

	config.Latest.Android = req.Value.AndroidVersion
	config.Latest.IOS = req.Value.IosVersion

	updatedYAMLData, err := updateYAML(config)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while updating YAML")
		return nil, err
	}

	err = writeToFile(filepath, updatedYAMLData)
	if err != nil {
		log.Error().Err(err).Msg("An error occurred while writing to file")
		return nil, err
	}

	log.Info().
		Str("new_android_version", req.Value.AndroidVersion).
		Str("new_ios_version", req.Value.IosVersion).
		Msg("Updated app versions in YAML")

	return &ogent.UpdateAppVersionsOK{
		Ok: true,
	}, nil
}
