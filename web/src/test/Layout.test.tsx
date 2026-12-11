import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { Layout } from '../components/Layout';

describe('Layout', () => {
  it('no longer renders the current-session summary rail', () => {
    const { container } = render(
      <Layout currentStep="scan" locale="en">
        <div>scan body</div>
      </Layout>
    );

    expect(container.querySelector('.workflow-summary-row')).toBeNull();
    expect(container.querySelector('.workflow-summary-card')).toBeNull();
    expect(container.querySelector('.workflow-summary-title')).toBeNull();
    expect(screen.queryByLabelText('Current Session')).toBeNull();
    expect(screen.getByText('scan body')).toBeInTheDocument();
  });

  it('keeps the light shell structure with a single-column page grid', () => {
    const { container } = render(
      <Layout currentStep="scan" locale="en">
        <div>scan body</div>
      </Layout>
    );

    expect(container.querySelector('.admin-shell')).not.toBeNull();
    expect(container.querySelector('.shell-brand')).not.toBeNull();
    expect(container.querySelector('.shell-brand-mark')).not.toBeNull();
    expect(container.querySelector('.shell-brand-copy')).not.toBeNull();
    expect(container.querySelector('.shell-session-card')).not.toBeNull();
    expect(container.querySelector('.shell-page')).not.toBeNull();
    expect(container.querySelector('.workflow-page-main')).not.toBeNull();
    expect(container.querySelector('.workflow-page-grid')).not.toBeNull();
    expect(container.querySelector('.workflow-page-aside')).toBeNull();
    expect(container.querySelectorAll('.context-card')).toHaveLength(0);
    expect(container.querySelectorAll('.shell-nav-item')).toHaveLength(4);
    expect(container.querySelector('.shell-nav-index')).toBeNull();
    expect(container.querySelectorAll('.shell-nav-check')).toHaveLength(0);
    expect(container.querySelector('.shell-sidebar')).not.toBeNull();
    expect(container.querySelector('.topbar-actions')).toBeNull();
  });

  it('renders the post-login shell with sidebar items on the review step', () => {
    const { container } = render(
      <Layout currentStep="review" locale="zh">
        <div>review content</div>
      </Layout>
    );

    expect(container.querySelector('.admin-shell')).not.toBeNull();
    expect(container.querySelectorAll('.shell-nav-item')).toHaveLength(4);
    expect(container.querySelector('.shell-nav-item.is-active')).not.toBeNull();
    expect(container.querySelectorAll('.shell-nav-check')).toHaveLength(3);
    expect(container.querySelector('.shell-nav-item.is-active .shell-nav-check')).toBeNull();
    expect(container.querySelector('.topbar')).toBeNull();
    expect(container.querySelector('.workflow-page-aside')).toBeNull();
    expect(container.querySelector('.workflow-summary-row')).toBeNull();
  });

  it('keeps shell markers structurally present after the shell radius refactor', () => {
    const { container } = render(
      <Layout currentStep="review" locale="zh">
        <div>review content</div>
      </Layout>
    );

    expect(container.querySelectorAll('.shell-nav-item')).toHaveLength(4);
    expect(container.querySelector('.shell-nav-index')).toBeNull();
    expect(container.querySelector('.shell-session-card')).not.toBeNull();
    expect(container.querySelectorAll('.workflow-summary-card')).toHaveLength(0);
  });

  it('renders the injected build time in the sidebar card', () => {
    vi.stubEnv('VITE_BUILD_TIME', '2026.04.02 18:30');

    const { container } = render(
      <Layout currentStep="scan" locale="zh">
        <div>scan body</div>
      </Layout>
    );

    expect(container.querySelector('.shell-session-card')).toHaveTextContent('构建时间');
    expect(container.querySelector('.shell-session-card')).toHaveTextContent('2026.04.02 18:30');
  });

  it('renders a fallback build time label when no build time is injected', () => {
    vi.stubEnv('VITE_BUILD_TIME', '');

    const { container } = render(
      <Layout currentStep="scan" locale="zh">
        <div>scan body</div>
      </Layout>
    );

    expect(container.querySelector('.shell-session-card')).toHaveTextContent('构建时间');
    expect(container.querySelector('.shell-session-card')).toHaveTextContent('未注入');
  });

  it('never renders a global back-to-scan button in the topbar', () => {
    const { container, rerender } = render(
      <Layout currentStep="scan" locale="en">
        <div>scan body</div>
      </Layout>
    );

    expect(screen.queryByRole('button')).toBeNull();
    expect(container.querySelector('.topbar-actions')).toBeNull();

    for (const step of ['bdinfo', 'editor', 'review'] as const) {
      rerender(
        <Layout currentStep={step} locale="en">
          <div>{step} body</div>
        </Layout>
      );
      expect(screen.queryByRole('button')).toBeNull();
      expect(container.querySelector('.topbar-actions')).toBeNull();
    }
  });
});
