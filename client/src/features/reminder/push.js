// Browser side of Web Push.

export const pushSupported = () =>
  typeof window !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

const decodeKey = (key) => Uint8Array.from(atob(key.replace(/-/g, '+').replace(/_/g, '/')), (char) => char.charCodeAt(0));

const sameKey = (buffer, key) => {
  const current = new Uint8Array(buffer ?? []);
  return current.length === key.length && current.every((byte, index) => byte === key[index]);
};

async function currentSubscription() {
  const registration = await navigator.serviceWorker.getRegistration();
  return registration ? registration.pushManager.getSubscription() : null;
}

/** True when this browser can still receive what the server sends. */
export async function isSubscribed() {
  return Notification.permission === 'granted' && Boolean(await currentSubscription());
}

/** Must be called straight from a tap, or browsers refuse to ask. */
export async function subscribe(publicKey) {
  const permission = await Notification.requestPermission();
  if (permission !== 'granted') throw new Error('Bạn chưa cho phép thông báo nên mình chưa nhắc được.');

  await navigator.serviceWorker.register('/sw.js');
  const registration = await navigator.serviceWorker.ready;
  const key = decodeKey(publicKey);
  let subscription = await registration.pushManager.getSubscription();
  // Left over from other server keys: it would never receive anything.
  if (subscription && !sameKey(subscription.options.applicationServerKey, key)) {
    await subscription.unsubscribe();
    subscription = null;
  }
  try {
    subscription ??= await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
  } catch {
    throw new Error('Trình duyệt chưa đăng ký được thông báo, bạn thử lại sau nhé.');
  }
  return subscription.toJSON();
}

export async function unsubscribe() {
  await (await currentSubscription())?.unsubscribe();
}
