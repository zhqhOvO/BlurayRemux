import { FormEvent, useState } from 'react';
import { Button } from '../../components/Button';
import { getMessages, type Locale } from '../../i18n';

type LoginPageProps = {
  locale?: Locale;
  onSuccess: (password: string) => Promise<void> | void;
  error?: string | null;
};

export function LoginPage({ locale = 'zh', onSuccess, error: externalError }: LoginPageProps) {
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const text = getMessages(locale);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!password.trim()) {
      setError(text.login.passwordRequired);
      return;
    }
    setError(null);
    await onSuccess(password.trim());
  };

  return (
    <section className="login-screen">
      <div className="login-card">
        <div className="login-art" aria-hidden="true">
          <span className="art-bubble art-b1" /><span className="art-bubble art-b2" /><span className="art-bubble art-b3" /><span className="art-bubble art-b4" />
          <img className="art-whale" src="/whale/hero-full.png" alt="" />
        </div>
        <div className="login-panel">
          <h2 className="login-title">{text.layout.appTitle}</h2>
          <form onSubmit={handleSubmit} className="login-form" noValidate>
            <div className="login-field">
              <input id="password" type="password" autoComplete="current-password" aria-label={text.login.passwordLabel} value={password}
                onChange={e=>setPassword(e.target.value)} placeholder={text.login.passwordPlaceholder} />
              <div className="login-error-slot" aria-live="polite">
                {error && <p className="login-error" role="alert">{error}</p>}
                {externalError && <p className="login-error" role="alert">{externalError}</p>}
              </div>
            </div>
            <Button type="submit" className="login-continue">{text.login.continueButton}</Button>
          </form>
        </div>
      </div>
    </section>
  );
}
