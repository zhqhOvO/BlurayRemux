import type { PropsWithChildren } from 'react';
import { getMessages, type Locale } from '../i18n';

export type WorkflowStep = 'login' | 'scan' | 'bdinfo' | 'editor' | 'review';

type LayoutProps = PropsWithChildren<{
  currentStep: WorkflowStep;
  locale: Locale;
}>;

const shellSteps: Exclude<WorkflowStep, 'login'>[] = ['scan', 'bdinfo', 'editor', 'review'];

export function Layout({ currentStep, locale, children }: LayoutProps) {
  const text = getMessages(locale);
  const buildTime = import.meta.env.VITE_BUILD_TIME || text.layout.buildTimeFallback;
  const activeStep = currentStep === 'login' ? 'scan' : currentStep;
  const activeIndex = shellSteps.indexOf(activeStep);

  return (
    <div className="admin-shell">
      <aside className="shell-sidebar">
        <div className="shell-brand">
          <div className="shell-brand-mark" aria-hidden="true" />
          <div className="shell-brand-copy">
            <strong>{text.layout.appTitle}</strong>
            <span>{text.layout.appSubtitle}</span>
          </div>
        </div>
        <nav aria-label={text.layout.shellNavAria} className="shell-nav">
          <ol className="shell-nav-list">
            {shellSteps.map((step, index) => {
              const isDone = index < activeIndex;
              return (
                <li key={step}>
                  <span
                    className={`shell-nav-item${step === activeStep ? ' is-active' : ''}${isDone ? ' is-done' : ''}`}
                  >
                    <span>{text.layout.steps[step]}</span>
                    {isDone ? (
                      <span className="shell-nav-check" aria-hidden="true">
                        ✓
                      </span>
                    ) : null}
                  </span>
                </li>
              );
            })}
          </ol>
        </nav>
        <div className="shell-session-card">
          <strong>{text.layout.buildTimeTitle}</strong>
          <p>{buildTime}</p>
        </div>
      </aside>

      <div className="shell-main">
        <main className="shell-page">
          <section className="workflow-page-grid">
            <div className="workflow-page-main">{children}</div>
          </section>
        </main>
      </div>
    </div>
  );
}
