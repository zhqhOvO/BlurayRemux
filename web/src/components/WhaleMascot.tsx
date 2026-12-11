import type { Locale } from '../i18n';

type Pose = 'hello' | 'reading' | 'ready';

export function WhaleMascot({ pose = 'hello' }: { pose?: Pose }) {
  return (
    <div className="whale-scene" aria-hidden="true">
      <span className="sea-bubbles" />
      <img className="whale-character" src={`/whale/${pose}.webp`} alt="" width="340" height="445" />
      <img className="whale-friend" src="/whale/mark.png" alt="" width="240" height="162" />
    </div>
  );
}

export function WhaleCredit({ locale }: { locale: Locale }) {
  return (
    <a className="whale-credit" href="/whale/CREDITS.txt" target="_blank" rel="noreferrer">
      {locale === 'zh' ? '角色素材' : 'Character art'} · YunYueSama
    </a>
  );
}
