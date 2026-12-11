import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { messages } from '../i18n';
import { LoginPage } from '../features/auth/LoginPage';

describe('LoginPage', () => {
  it('removes the unused login subtitle from both locale message sets', () => {
    expect('subtitle' in messages.zh.login).toBe(false);
    expect('subtitle' in messages.en.login).toBe(false);
  });

  it('renders the standalone light login card without the admin shell', () => {
    render(<LoginPage locale="zh" onSuccess={vi.fn()} />);

    const continueButton = screen.getByRole('button', { name: /登录/ });
    expect(document.querySelector('.admin-shell')).toBeNull();
    expect(screen.getByRole('heading', { name: /Deep Remux/i }).closest('.login-screen')).not.toBeNull();
    expect(screen.getByRole('heading', { name: /Deep Remux/i }).closest('.login-card')).not.toBeNull();
    expect(screen.queryByText(/single-user local access/i)).toBeNull();
    expect(continueButton).toHaveClass('login-continue');
    expect(continueButton).toHaveClass('ui-button-primary');
  });

  it('requires a password before submitting', () => {
    const onSuccess = vi.fn();
    render(<LoginPage locale="zh" onSuccess={onSuccess} />);

    fireEvent.click(screen.getByRole('button', { name: /登录/ }));

    expect(onSuccess).not.toHaveBeenCalled();
    expect(screen.getByText(/请输入密码/)).toBeInTheDocument();
  });

  it('submits a trimmed password from the redesigned login card', () => {
    const onSuccess = vi.fn();
    render(<LoginPage locale="zh" onSuccess={onSuccess} />);

    fireEvent.change(screen.getByLabelText(/密码/), {
      target: { value: '  my-secret  ' },
    });
    fireEvent.click(screen.getByRole('button', { name: /登录/ }));

    expect(onSuccess).toHaveBeenCalledWith('my-secret');
  });
});
