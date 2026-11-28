# Transit Route Calculator

`trc` (Transit Route Calculator) は鉄道やバスの乗り換え検索を行うGo製CLIで、単一バイナリで動作する。現在は都営交通のGTFSデータの取得に対応している。

## データの取得

Goでビルドし、初回取得または更新を実行する。

```sh
go build -o trc ./cmd/trc
./trc setup
./trc update
```

保存先はOSのユーザーキャッシュディレクトリの `trc` で、`--data-dir` で変更できる。両データの取得に成功した場合のみ新しいデータへ切り替える。取得したZIPと取得日時は保存先の `current` から参照できる。

## 対象とデータ

対象は都営地下鉄、日暮里・舎人ライナー、東京さくらトラム（都電荒川線）と都営バスである。経路検索では鉄道とバスの乗換候補を駅・停留所の位置や接続情報から求める方針である。GTFSには徒歩経路や乗換所要時間の詳細がないため、検索結果には推定値を含む予定である。

データの提供者は東京都交通局・公共交通オープンデータ協議会である。[鉄道GTFS](https://ckan.odpt.org/dataset/train-toei)と[バスGTFS](https://ckan.odpt.org/dataset/b_bus_gtfs_jp-toei)は[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.ja)で提供される。取得時にデータは改変しない。データの正確性や完全性は保証されないため、利用前に公式の運行情報を確認する。
