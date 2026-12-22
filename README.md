# gaze-it

https://hashrock.github.io/gaze-it/

UI のスクリーンショット 1 枚から、見られやすい場所と、色や輪郭が目立つ場所を点検する。画像を開くと、見られやすい順に巡る一例を見せる。見つけてほしいものを囲むと、3 秒以内に見る人の割合と、それより先に目に入りそうな場所を出す。画像はブラウザの外に送らない。

```sh
pnpm install
pnpm dev
```

検査は `pnpm test`、本番ビルドは `pnpm build`。

見られやすさの推定は、UEyes(Jiang et al. 2023、CC BY 4.0)の実測データに合わせた。データはこのリポジトリに含まない。
