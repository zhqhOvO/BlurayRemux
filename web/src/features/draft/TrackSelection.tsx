import type { Draft, DraftTrack } from '../../api/types';
import { Button } from '../../components/Button';
import { Switch } from '../../components/Switch';
import { getMessages, type Locale } from '../../i18n';
import { applyRecommendedTrackSelection, setExclusiveDefault, toggleTrackSelected } from './trackTable';

type TrackGroup = 'audio' | 'subtitles';
type Props = { draft: Draft; locale: Locale; onChange: (next: Draft) => void };

export function TrackSelection({ draft, locale, onChange }: Props) {
  const text = getMessages(locale);

  const updateAudio = (audio: DraftTrack[]) => {
    onChange({ ...draft, audio });
  };

  const updateSubtitles = (subtitles: DraftTrack[]) => {
    onChange({ ...draft, subtitles });
  };

  const updateAudioTrack = (trackId: string, updater: (track: DraftTrack) => DraftTrack) => {
    updateAudio(draft.audio.map((track) => (track.id === trackId ? updater(track) : track)));
  };

  const updateSubtitleTrack = (trackId: string, updater: (track: DraftTrack) => DraftTrack) => {
    updateSubtitles(draft.subtitles.map((track) => (track.id === trackId ? updater(track) : track)));
  };

  const renderTrackTable = (group: TrackGroup, tracks: DraftTrack[]) => {
    const isAudioTable = group === 'audio';

    return (
      <div className="track-section-panel">
        <div className="track-table-wrap">
          <table className="track-editor-table" aria-label={isAudioTable ? text.editor.audioHeading : text.editor.subtitlesHeading}>
            <colgroup>
              <col className="col-track" />
              <col className="col-language" />
              {isAudioTable ? <col className="col-audio-format" /> : null}
              <col className="col-include" />
              <col className="col-default" />
            </colgroup>
            <thead>
              <tr>
                <th scope="col">{text.editor.columns.track}</th>
                <th scope="col">{text.editor.columns.language}</th>
                {isAudioTable ? <th scope="col">{text.editor.columns.audioFormat}</th> : null}
                <th scope="col">{text.editor.columns.include}</th>
                <th scope="col">{text.editor.columns.default}</th>
              </tr>
            </thead>
            <tbody>
              {tracks.map((track) => (
                <tr key={track.id} className={track.selected ? 'is-selected' : 'is-muted'}>
                  <td>
                    <input
                      type="text"
                      className="track-name-input"
                      aria-label={text.editor.trackName(track.name)}
                      value={track.name}
                      onChange={(event) => {
                        if (group === 'audio') {
                          updateAudioTrack(track.id, (current) => ({ ...current, name: event.target.value }));
                          return;
                        }
                        updateSubtitleTrack(track.id, (current) => ({ ...current, name: event.target.value }));
                      }}
                    />
                  </td>
                  <td>
                    <input
                      type="text"
                      className="track-language-input"
                      aria-label={text.editor.language(track.name)}
                      value={track.language}
                      onChange={(event) => {
                        if (group === 'audio') {
                          updateAudioTrack(track.id, (current) => ({
                            ...current,
                            language: event.target.value,
                          }));
                          return;
                        }
                        updateSubtitleTrack(track.id, (current) => ({
                          ...current,
                          language: event.target.value,
                        }));
                      }}
                    />
                  </td>
                  {isAudioTable ? <td className="track-audio-format-cell">{track.codecLabel || ''}</td> : null}
                  <td className="track-toggle-cell">
                    <Switch
                      aria-label={text.editor.include(track.name)}
                      checked={track.selected}
                      onChange={() => {
                        if (group === 'audio') {
                          updateAudio(toggleTrackSelected(draft.audio, track.id));
                          return;
                        }
                        updateSubtitles(toggleTrackSelected(draft.subtitles, track.id));
                      }}
                    />
                  </td>
                  <td className="track-toggle-cell">
                    <Switch
                      aria-label={text.editor.default(track.name)}
                      checked={track.default}
                      disabled={!track.selected}
                      onChange={() => {
                        if (group === 'audio') {
                          updateAudio(setExclusiveDefault(draft.audio, track.default ? '' : track.id));
                          return;
                        }
                        updateSubtitles(setExclusiveDefault(draft.subtitles, track.default ? '' : track.id));
                      }}
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    );
  };

  return (
    <>
      <section className="editor-track-section editor-section-card">
        <div className="section-heading">
          <h3>{text.editor.audioHeading}</h3>
          <div className="section-heading-actions">
            <Button
              variant="subtle"
              className="section-heading-button"
              aria-label={text.editor.recommendAudio}
              onClick={() => updateAudio(applyRecommendedTrackSelection(draft.audio))}
            >
              {text.editor.recommendButton}
            </Button>
          </div>
        </div>
        {renderTrackTable('audio', draft.audio)}
      </section>

      <section className="editor-track-section editor-section-card">
        <div className="section-heading">
          <h3>{text.editor.subtitlesHeading}</h3>
          {draft.subtitles.length > 0 ? (
            <div className="section-heading-actions">
              <Button
                variant="subtle"
                className="section-heading-button"
                aria-label={text.editor.recommendSubtitles}
                onClick={() => updateSubtitles(applyRecommendedTrackSelection(draft.subtitles))}
              >
                {text.editor.recommendButton}
              </Button>
            </div>
          ) : null}
        </div>
        {draft.subtitles.length === 0 ? (
          <p className="muted-text">{text.editor.noSubtitles}</p>
        ) : (
          renderTrackTable('subtitles', draft.subtitles)
        )}
      </section>
    </>
  );
}
