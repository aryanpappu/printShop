// New-order alerts on the print queue: a short beep made with the Web Audio
// API (no sound file to download) and a browser notification.

const MUTE_KEY = 'chhapo.queue.muted';

let audio: AudioContext | null = null;

/**
 * Browsers only let a page play sound after the user has interacted with it,
 * so the queue calls this on the first tap or key press.
 */
export function unlockSound(): void {
    if (typeof window === 'undefined' || !('AudioContext' in window)) return;
    audio ??= new AudioContext();
    if (audio.state === 'suspended') void audio.resume();
}

/** Two short rising tones, loud enough to hear over a photocopier. */
export function beep(): void {
    if (!audio || audio.state !== 'running') return;

    const start = audio.currentTime;
    [880, 1320].forEach((frequency, i) => {
        const oscillator = audio!.createOscillator();
        const gain = audio!.createGain();
        const at = start + i * 0.18;
        oscillator.type = 'sine';
        oscillator.frequency.value = frequency;
        gain.gain.setValueAtTime(0.0001, at);
        gain.gain.exponentialRampToValueAtTime(0.35, at + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.0001, at + 0.16);
        oscillator.connect(gain).connect(audio!.destination);
        oscillator.start(at);
        oscillator.stop(at + 0.17);
    });
}

export function isMuted(): boolean {
    try {
        return window.localStorage.getItem(MUTE_KEY) === '1';
    } catch {
        return false;
    }
}

export function setMuted(muted: boolean): void {
    try {
        if (muted) window.localStorage.setItem(MUTE_KEY, '1');
        else window.localStorage.removeItem(MUTE_KEY);
    } catch {
        // Private browsing may refuse storage; muting still works until reload.
    }
}

export type NotifyPermission = NotificationPermission | 'unsupported';

export function notifyPermission(): NotifyPermission {
    return typeof window !== 'undefined' && 'Notification' in window ? Notification.permission : 'unsupported';
}

/** Asks for permission. Call it only from a button the user pressed. */
export async function askNotifyPermission(): Promise<NotifyPermission> {
    if (notifyPermission() === 'unsupported') return 'unsupported';
    return Notification.requestPermission();
}

export function notify(title: string, body: string): void {
    if (notifyPermission() !== 'granted') return;
    try {
        const notification = new Notification(title, { body, tag: 'chhapo-new-order' });
        notification.onclick = () => {
            window.focus();
            notification.close();
        };
    } catch {
        // Android Chrome only shows notifications from a service worker; the
        // sound and the tab title still tell staff about the order.
    }
}
