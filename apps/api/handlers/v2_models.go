package handlers

import "gigtape/domain"

type providerSessionIDsJSON struct {
	Spotify    string `json:"spotify,omitempty"`
	AppleMusic string `json:"apple_music,omitempty"`
}

type multiProviderCreationRequest struct {
	TargetServices []domain.MusicService  `json:"target_services"`
	Sessions       providerSessionIDsJSON `json:"sessions,omitempty"`
}

type providerPlaylistResultJSON struct {
	Service          domain.MusicService         `json:"service"`
	PlaylistID       string                      `json:"playlist_id"`
	PlaylistURL      string                      `json:"playlist_url"`
	Status           domain.PlaylistResultStatus `json:"status"`
	MatchedTracks    []trackJSON                 `json:"matched_tracks"`
	UnmatchedTracks  []string                    `json:"unmatched_tracks"`
	SkippedArtists   []string                    `json:"skipped_artists"`
	RecoveredTracks  []recoveredTrackJSON        `json:"recovered_tracks"`
	UnresolvedTracks []string                    `json:"unresolved_tracks"`
	AppendError      string                      `json:"append_error,omitempty"`
	Error            string                      `json:"error,omitempty"`
}

type multiProviderCreationResponse struct {
	Results []providerPlaylistResultJSON `json:"results"`
}

type transferJobRequest struct {
	SourceService      domain.MusicService `json:"source_service"`
	DestinationService domain.MusicService `json:"destination_service"`
	PlaylistIDs        []string            `json:"playlist_ids"`
}

type transferJobJSON struct {
	ID                 string                   `json:"id"`
	SourceService      domain.MusicService      `json:"source_service"`
	DestinationService domain.MusicService      `json:"destination_service"`
	Status             domain.TransferJobStatus `json:"status"`
	Progress           int                      `json:"progress"`
	Items              []transferJobItemJSON    `json:"items"`
	CreatedAt          string                   `json:"created_at"`
	UpdatedAt          string                   `json:"updated_at"`
}

type transferJobItemJSON struct {
	SourcePlaylistID   string                       `json:"source_playlist_id"`
	SourcePlaylistName string                       `json:"source_playlist_name"`
	Status             domain.TransferJobItemStatus `json:"status"`
	Progress           int                          `json:"progress"`
	Result             providerPlaylistResultJSON   `json:"result"`
	Error              string                       `json:"error,omitempty"`
}

type retryPreviewRequest struct {
	ContextType string `json:"context_type"`
	ContextID   string `json:"context_id"`
}

type retryPreviewResponse struct {
	Recovered  []recoveredTrackJSON `json:"recovered"`
	Unresolved []string             `json:"unresolved"`
}

type retryConfirmRequest struct {
	ContextType string               `json:"context_type"`
	ContextID   string               `json:"context_id"`
	Recovered   []recoveredTrackJSON `json:"recovered"`
}

type recoveredTrackJSON struct {
	OriginalTitle string              `json:"original_title"`
	Track         trackJSON           `json:"track"`
	ProviderID    string              `json:"provider_id,omitempty"`
	ProviderURI   string              `json:"provider_uri,omitempty"`
	Service       domain.MusicService `json:"service"`
	PlaylistID    string              `json:"playlist_id"`
}

func toProviderResultJSON(r domain.ProviderPlaylistResult) providerPlaylistResultJSON {
	out := toPlaylistResultV2JSON(r.Result)
	out.Service = r.Service
	if out.Service == "" {
		out.Service = r.Result.Service
	}
	out.Error = r.Error
	if out.Status == "" {
		if r.Error != "" {
			out.Status = domain.PlaylistResultStatusFailed
		} else {
			out.Status = domain.PlaylistResultStatusCompleted
		}
	}
	return out
}

func toPlaylistResultV2JSON(r domain.PlaylistResult) providerPlaylistResultJSON {
	base := toResultJSON(r)
	recovered := make([]recoveredTrackJSON, 0, len(r.RecoveredTracks))
	for _, t := range r.RecoveredTracks {
		recovered = append(recovered, toRecoveredTrackJSON(t))
	}
	unresolved := r.UnresolvedTracks
	if unresolved == nil {
		unresolved = []string{}
	}
	return providerPlaylistResultJSON{
		Service:          r.Service,
		PlaylistID:       r.PlaylistID,
		PlaylistURL:      base.PlaylistURL,
		Status:           r.Status,
		MatchedTracks:    base.MatchedTracks,
		UnmatchedTracks:  base.UnmatchedTracks,
		SkippedArtists:   base.SkippedArtists,
		RecoveredTracks:  recovered,
		UnresolvedTracks: unresolved,
		AppendError:      r.AppendError,
	}
}

func toTransferJobJSON(job domain.TransferJob) transferJobJSON {
	items := make([]transferJobItemJSON, 0, len(job.Items))
	for _, item := range job.Items {
		items = append(items, transferJobItemJSON{
			SourcePlaylistID:   item.SourcePlaylistID,
			SourcePlaylistName: item.SourcePlaylistName,
			Status:             item.Status,
			Progress:           item.Progress,
			Result:             toPlaylistResultV2JSON(item.Result),
			Error:              item.Error,
		})
	}
	return transferJobJSON{
		ID:                 job.ID,
		SourceService:      job.SourceService,
		DestinationService: job.DestinationService,
		Status:             job.Status,
		Progress:           job.Progress,
		Items:              items,
		CreatedAt:          job.CreatedAt,
		UpdatedAt:          job.UpdatedAt,
	}
}

func toRetryPreviewJSON(preview domain.RetryPreview) retryPreviewResponse {
	recovered := make([]recoveredTrackJSON, 0, len(preview.Recovered))
	for _, t := range preview.Recovered {
		recovered = append(recovered, toRecoveredTrackJSON(t))
	}
	unresolved := preview.Unresolved
	if unresolved == nil {
		unresolved = []string{}
	}
	return retryPreviewResponse{Recovered: recovered, Unresolved: unresolved}
}

func toRecoveredTrackJSON(t domain.RecoveredTrack) recoveredTrackJSON {
	return recoveredTrackJSON{
		OriginalTitle: t.OriginalTitle,
		Track:         trackJSON{Title: t.Track.Title, ArtistName: t.Track.ArtistName},
		ProviderID:    t.ProviderID,
		ProviderURI:   t.ProviderURI,
		Service:       t.Service,
		PlaylistID:    t.PlaylistID,
	}
}
