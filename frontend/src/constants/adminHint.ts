// 公開画面に「管理画面」へのリンクを出すかどうかの目印の Cookie。ブラウザの JS から読めるよう HttpOnly にしない。
// 値は固定の "1" で、トークンなどの秘密の値は入れない。表示のためだけに使い、認可には使わない（認可は Go が行う）
export const ADMIN_HINT_COOKIE = "admin_hint";
export const ADMIN_HINT_VALUE = "1";
