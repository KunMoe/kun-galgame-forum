package apiv1

import (
	"context"
	"errors"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	resourceRepo "kun-galgame-api/internal/platform/galgame/resource/repository"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
	"kun-galgame-api/pkg/problem"
)

func (s *Service) getGalgameResource(ctx context.Context, in *resourceIDInput) (*resourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	row, _, p := s.visibleResource(ctx, in.ResourceID)
	if p != nil {
		return nil, p
	}
	out, p := s.one(ctx, row, httpapi.User(ctx))
	if p != nil {
		return nil, p
	}
	if err := s.store.IncrementView(ctx, row.ID); err != nil {
		if errors.Is(err, resourceRepo.ErrNotFound) {
			return nil, notFound()
		}
		return nil, problem.Internal(err)
	}
	out.ViewCount++
	return &resourceOutput{Body: out}, nil
}

const letmoeOrigin = "https://www.letmoe.com"

func (s *Service) getGalgameResourceRelocation(ctx context.Context, in *resourceIDInput) (*relocationOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	id, ok := parseID(in.ResourceID)
	if !ok {
		return nil, notFound()
	}
	moved, found, err := s.store.Relocation(ctx, id)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if !found {
		return nil, notFound()
	}
	url := letmoeOrigin + "/game/" + strconv.Itoa(moved.WorkID)
	if moved.DestinationPublic {
		url = letmoeOrigin + "/resource/" + strconv.FormatInt(moved.DestinationID, 10)
	}
	return &relocationOutput{Body: GalgameResourceRelocation{
		Object: "galgame_resource_relocation", ResourceID: repr.ID(id), WorkID: repr.ID(moved.WorkID), URL: url,
	}}, nil
}

func (s *Service) createGalgameResourceDownload(ctx context.Context, in *resourceIDInput) (*downloadOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	row, _, p := s.visibleResource(ctx, in.ResourceID)
	if p != nil {
		return nil, p
	}
	links, err := s.store.LinkRows(ctx, row.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	if err := s.store.IncrementDownload(ctx, row.ID); err != nil {
		if errors.Is(err, resourceRepo.ErrNotFound) {
			return nil, notFound()
		}
		return nil, problem.Internal(err)
	}
	return &downloadOutput{Body: GalgameResourceDownload{
		Object:              "galgame_resource_download",
		DownloadURLs:        typedURLs(linkURLs(links)),
		ExpiredDownloadURLs: expiredURLs(links),
		ExtractionCode:      row.Code, ArchivePassword: row.Password,
	}}, nil
}

func (s *Service) getGalgameResourceSource(ctx context.Context, in *resourceIDInput) (*sourceOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	user, p := s.requireActive(ctx)
	if p != nil {
		return nil, p
	}
	row, _, p := s.visibleResource(ctx, in.ResourceID)
	if p != nil {
		return nil, p
	}
	if !canEditResource(row.UserID, user) {
		return nil, permissionRequired()
	}
	links, err := s.store.Links(ctx, row.ID)
	if err != nil {
		return nil, problem.Internal(err)
	}
	langs := languagesOf(*row)
	plats, runs := platformsOf(*row)
	return &sourceOutput{Body: GalgameResourceSource{
		Object: "galgame_resource_source", ResourceID: repr.ID(row.ID),
		ResourceType: resourcevocab.CompatType(row.Type), Title: row.Title, VersionLabel: versionToken(row.VersionLabel),
		ResourceLanguages: typedLangs(langs), ResourcePlatforms: typedPlats(plats), ResourceRuntimes: typedRuns(runs),
		Size: row.Size, DownloadURLs: typedURLs(links),
		ExtractionCode: row.Code, ArchivePassword: row.Password, ContentMarkdown: row.Note,
	}}, nil
}
