package vu

import (
	"context"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/appversion"
	"freefrom.space/nobot/core/platform"
	ogent "freefrom.space/nobot/ogent/vp"
	"github.com/rs/zerolog/log"
)

func (p *ApiHandler) GetLatestAppVersions(ctx context.Context) (*ogent.GetLatestAppVersionsOK, error) {
	androidVersion, err := p.DbClient.AppVersion.Query().
		Where(appversion.HasPlatformWith(platform.IDEQ("android"))).
		Order(core.Desc(appversion.FieldReleaseDate)).
		First(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while fetching the latest android version")
		return nil, err
	}

	iosVersion, err := p.DbClient.AppVersion.Query().
		Where(appversion.HasPlatformWith(platform.IDEQ("ios"))).
		Order(core.Desc(appversion.FieldReleaseDate)).
		First(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while fetching the latest ios version")
		return nil, err
	}

	return &ogent.GetLatestAppVersionsOK{
		AndroidVersion: androidVersion.Version,
		IosVersion:     iosVersion.Version,
	}, nil
}

func (p *ApiHandler) UpdateAppVersions(ctx context.Context, req ogent.OptUpdateAppVersionsReq) (*ogent.UpdateAppVersionsOK, error) {
	// Fetch Android platform ID
	androidPlatform, err := p.DbClient.Platform.Query().Where(platform.IDEQ("android")).Only(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while fetching Android platform ID")
		return nil, err
	}

	// Insert new AppVersion for Android
	_, err = p.DbClient.AppVersion.Create().
		SetVersion(req.Value.AndroidVersion).
		//SetPlatformID("android").
		SetPlatform(androidPlatform).
		Save(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while inserting Android version into DB")
		return nil, err
	}

	// Fetch iOS platform ID
	iosPlatform, err := p.DbClient.Platform.Query().Where(platform.IDEQ("ios")).Only(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while fetching iOS platform ID")
		return nil, err
	}

	// Insert new AppVersion for iOS
	_, err = p.DbClient.AppVersion.Create().
		SetVersion(req.Value.IosVersion).
		SetPlatform(iosPlatform).
		Save(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Msg("An error occurred while inserting iOS version into DB")
		return nil, err
	}

	return &ogent.UpdateAppVersionsOK{
		Ok: true,
	}, nil
}
