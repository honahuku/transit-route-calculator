# Transit Route Calculator

`trc` (Transit Route Calculator) は鉄道やバスの乗り換え検索を行うGo製CLI。単一バイナリで動作する。

## データの取得

Goでビルドし、初回取得または更新を実行する。

```sh
go build -o trc ./cmd/trc
./trc setup
./trc update
```

保存先はOSのユーザーキャッシュディレクトリの `trc` で、`--data-dir` で変更できる。両データの取得に成功した場合のみ新しいデータへ切り替える。取得したZIPと取得日時は保存先の `current` から参照できる。

## 対象とデータ

対象
- 都営地下鉄
- 日暮里・舎人ライナー
- 東京さくらトラム（都電荒川線）
- 都営バス

経路検索では、鉄道駅とバス標柱の組み合わせを含め、直線距離が300メートル以内の乗降地点を乗換候補とする。所要時間は毎分80メートルで歩くと仮定して分単位に切り上げ、鉄道を含む乗換には5分を加える。バス同士の乗換は最低2分とする。

この乗換判定は仮定に基づく。道路の横断、駅の出入口や階段、実際の徒歩経路は考慮していないため、利用前に実際の経路と乗換時間を確認する必要がある。

## ライセンス
データの提供者は東京都交通局・公共交通オープンデータ協議会である。[鉄道GTFS](https://ckan.odpt.org/dataset/train-toei)と[バスGTFS](https://ckan.odpt.org/dataset/b_bus_gtfs_jp-toei)は[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.ja)で提供される。
