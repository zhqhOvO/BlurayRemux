import { useEffect, useRef } from 'react';
import type { Draft, DraftTrack, Job, ParsedBDInfo, SourceEntry } from '../../api/types';
import { Button } from '../../components/Button';
import { getMessages, type Locale } from '../../i18n';
import { SummaryCard } from '../../components/SummaryCard';
import { StatusBadge } from '../../components/StatusBadge';

type ReviewPageProps = {
  locale?: Locale;
  source: SourceEntry;
  bdinfo: ParsedBDInfo;
  draft: Draft;
  outputFilename: string;
  outputPath: string;
  onFilenameChange?: (value: string) => void;
  submitting: boolean;
  stoppingJob?: boolean;
  startDisabled: boolean;
  submitError: string | null;
  currentJob: Job | null;
  currentLog: string;
  onBack: () => void;
  onStartNextRemux: () => Promise<void> | void;
  onStopCurrentJob?: () => Promise<void> | void;
  onSubmit: () => Promise<void> | void;
};

function renderTrackFlags(track: DraftTrack, text: ReturnType<typeof getMessages>) {
  if (!track.default && !track.forced) {
    return null;
  }
  return (
    <>
      {track.default ? <span className="track-flag">{text.review.defaultFlag}</span> : null}
      {track.forced ? <span className="track-flag track-forced">{text.review.forcedFlag}</span> : null}
    </>
  );
}

export function ReviewPage({
  locale = 'zh',
  source,
  bdinfo,
  draft,
  outputFilename,
  outputPath,
  onFilenameChange,
  submitting,
  stoppingJob = false,
  startDisabled,
  submitError,
  currentJob,
  currentLog,
  onBack,
  onStartNextRemux,
  onStopCurrentJob = () => {},
  onSubmit,
}: ReviewPageProps) {
  const text = getMessages(locale);
  const logRef = useRef<HTMLPreElement | null>(null);
  const selectedAudio = draft.audio.filter((track) => track.selected);
  const selectedSubtitles = draft.subtitles.filter((track) => track.selected);
  const progressPercent =
    currentJob?.status === 'succeeded'
      ? 100
      : Math.max(0, Math.min(100, currentJob?.progressPercent ?? 0));

  useEffect(() => {
    if (!logRef.current) {
      return;
    }
    logRef.current.scrollTop = logRef.current.scrollHeight;
  }, [currentLog, currentJob?.id]);

  return (
    <section className="workspace-card page-panel review-panel review-workspace">
      <div className="workspace-header">
        <div>
          <h2>{text.review.title}</h2>
          <p className="panel-description">{text.review.description}</p>
        </div>
        <div className="review-actions">
          <div className="review-actions-primary">
            <Button variant="subtle" onClick={onBack}>
              {text.review.backButton}
            </Button>
            <Button onClick={() => void onSubmit()} disabled={submitting || startDisabled || stoppingJob}>
              {submitting ? text.review.startingRemuxButton : text.review.startRemuxButton}
            </Button>
            <Button
              className="review-stop"
              onClick={() => void onStopCurrentJob()}
              disabled={submitting || stoppingJob || currentJob?.status !== 'running'}
            >
              {stoppingJob ? text.review.stoppingRemuxButton : text.review.stopRemuxButton}
            </Button>
          </div>
          <div className="review-actions-secondary">
            {currentJob && currentJob.status !== 'running' ? (
              <Button variant="subtle" onClick={() => void onStartNextRemux()}>
                {text.review.startNextRemuxButton}
              </Button>
            ) : null}
          </div>
        </div>
      </div>

      <label className="review-filename-field" htmlFor="review-output-filename">
        <span>{text.editor.outputFilename}</span>
        <input
          id="review-output-filename"
          type="text"
          value={outputFilename}
          onChange={(event) => onFilenameChange?.(event.target.value)}
        />
      </label>

      <section className="review-track-panel review-section-card">
        <div className="section-heading">
          <h3>{text.review.finalTrackList}</h3>
        </div>
        <ol className="ordered-track-list">
          <li className="review-track-row">
            <span className="review-kind kind-video">{text.review.video}</span>
            <span className="review-track-copy">
              <span className="review-track-name">{draft.video.name}</span>
              <span className="review-track-meta">
                <code>{draft.video.codec}</code>
                <code>{draft.video.resolution}</code>
                {draft.video.hdrType ? <code>{draft.video.hdrType}</code> : null}
              </span>
            </span>
          </li>
          {selectedAudio.map((track) => (
            <li key={`audio-${track.id}`} className="review-track-row">
              <span className="review-kind kind-audio">{text.review.audio}</span>
              <span className="review-track-copy">
                <span className="review-track-name">{track.name}</span>
                <span className="review-track-meta">
                  <code>{track.language}</code>
                  {renderTrackFlags(track, text)}
                </span>
              </span>
            </li>
          ))}
          {selectedSubtitles.map((track) => (
            <li key={`sub-${track.id}`} className="review-track-row">
              <span className="review-kind kind-subtitle">{text.review.subtitle}</span>
              <span className="review-track-copy">
                <span className="review-track-name">{track.name}</span>
                <span className="review-track-meta">
                  <code>{track.language}</code>
                  {renderTrackFlags(track, text)}
                </span>
              </span>
            </li>
          ))}
        </ol>
      </section>

      {submitError ? <p className="error-text">{submitError}</p> : null}

      {currentJob ? (
        <section className="job-console current-job-panel review-section-card">
          <div className="job-console-header">
            <div>
              <p className="context-kicker">{text.review.currentRemux}</p>
              <h3>{currentJob.outputName}</h3>
            </div>
            <StatusBadge status={currentJob.status} locale={locale} />
          </div>
          <div className="job-console-grid">
            <SummaryCard
              className="review-summary-card review-summary-card-full"
              label={text.review.path}
              value={currentJob.outputPath}
            />
          </div>
          <div className="current-job-progress">
            <div className="row">
              <h4>{text.review.progress}</h4>
              <strong>{progressPercent}%</strong>
            </div>
            <div
              className="progress-bar"
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={progressPercent}
            >
              <div className="progress-bar-fill" style={{ width: `${progressPercent}%` }} />
            </div>
          </div>
          {currentJob.commandPreview ? (
            <div className="current-job-command console-block">
              <h4>{text.review.commandPreview}</h4>
              <pre className="command-preview scroll-panel">{currentJob.commandPreview}</pre>
            </div>
          ) : null}
          {currentJob.message ? <p className="error-text">{currentJob.message}</p> : null}
          <div className="console-block">
            <h4>{text.review.logOutput}</h4>
            <pre ref={logRef} className="job-log scroll-panel">{currentLog || text.review.waitingForLogOutput}</pre>
          </div>
        </section>
      ) : null}
    </section>
  );
}
