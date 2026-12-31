# gaze-it

https://hashrock.github.io/gaze-it/

UI のスクリーンショット 1 枚から、最初に目が行く場所と、まわりから浮いている場所を点検する。画像を開くと、見られやすい順に巡る一例を見せる。見つけてほしいものを囲むと、3 秒以内に見る人の割合と、それより先に目に入りそうな場所を出す。画像はブラウザの外に送らない。

```sh
cd web
pnpm install
pnpm dev
```

検査は `web` で `pnpm test`、本番ビルドは `pnpm build`。

## Mac アプリ

[ダウンロード](https://github.com/hashrock/gaze-it/releases/latest)(macOS 13 以降、Apple シリコン / Intel。署名と公証済み)

メニューバーに常駐し、撮った画面をその場で点検する。画面と計算は Go だけで書き、[MyGo](https://mygo.run) で動かす。アイコンのメニューから、範囲・ウィンドウ・画面全体を撮る。初めて撮るときに、macOS の「画面収録」の許可がいる。

```sh
cd mac
go tool mygo dev     # 開発
go tool mygo build   # build/ に .app と .dmg を作る
```

検査は `mac` で `go test ./...`。ビルドは署名なしだと、作り直すたびに画面収録の許可がやり直しになる。手元の証明書を `-sign` で渡すと残る。

## CLI

エージェントが、自分の作った画面をスクリーンショットで点検するための CLI。見られやすさと、ゴールより先に目に入りそうな場所を出す。

```sh
go install github.com/hashrock/gaze-it/cli/gaze-it@latest
gaze-it shot.png --goal 保存=1188,800,132,44 --out overlay.png
gaze-it budget shot.png --region 操作=1188,800,132,44 --region 割り込み=300,108,1020,72   # 画面の刺激の内訳
gaze-it search shot.png --target 保存=1188,800,132,44   # 同じ色の紛らわしい候補
gaze-it rank shot.png --item 見出し=80,120,240,32 --item 価格=80,200,160,30   # 大事な順と見た目の強さの食い違い
gaze-it --skill   # エージェント向けの手順書
```

検査は `cli` で `go test ./...`。ブラウザ版と同じ結果になることも確かめる。

見られやすさの推定は、UEyes(Jiang et al. 2023、CC BY 4.0)の実測データに合わせた。データはこのリポジトリに含まない。
