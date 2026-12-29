<!-- =============================================================================
HYDRA-UMC-TOOL-CLI - Command-line interface for fleet DevOps
Copyright (C) JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
GPL-3.0-or-later - see LICENSE
============================================================================= -->

<p align="center">
  <img src="images/HYDRA_UMC_BANNER.svg" alt="HYDRA-UMC-TOOL-CLI banner" width="100%">
</p>

# 🛠️ HYDRA-UMC-TOOL-CLI

<p align="center"><a href="README.md">🇺🇸 English</a> | <a href="README_spa.md">🇪🇸 Español</a> | <a href="README_fra.md">🇫🇷 Français</a> | <a href="README_ita.md">🇮🇹 Italiano</a> | <a href="README_deu.md">🇩🇪 Deutsch</a> | <a href="README_zho.md">🇨🇳 简体中文</a> | 🇯🇵 <b>日本語</b> | <a href="README_por.md">🇵🇹 Português</a></p>

### 🛠️ フリート DevOps と自動化のためのコマンドラインインターフェース

<p align="center">
  <img src="https://img.shields.io/badge/License-GPL%203.0--or--later-blue.svg" alt="GPL 3.0 or later">
  <img src="https://img.shields.io/badge/Language-Go-00ADD8.svg" alt="Language">
  <img src="https://img.shields.io/badge/Feature-Fleet%20DevOps-blue.svg" alt="Feature">
  <img src="https://img.shields.io/badge/Tests-320%20passing-2ea44f.svg" alt="Tests">
  <img src="https://img.shields.io/badge/Version-0.2.5-0f6cbd.svg" alt="Version">
  <img src="https://img.shields.io/badge/Maturity-functional-0F6CBD.svg" alt="Maturity">
</p>

---

**正直な現状確認 - 実際に今動くもの:** `version`、`status`、`robots`、`claims`、`claim`、`release`、`limits`、`jog-arm`、`jog`、`table`、`robot`、`audit`、`doctor`、`connections`、`liveness`、`ecosystem-health`、`plan-simulate`、`config validate`、`config apply --dry-run`、そして対話型の `shell`（`main.go`、`server.go`、`robots.go`、`control.go`、`doctor.go`、`observe.go`、`plansim.go`、`config.go`、`shell.go`、`exitcode.go`）は、127件のテストがすべて通過している（`go test ./...`）、実際に動く本物の Go コードであり — 偽サーバーに対する本物の `net/http`/`httptest` の往復通信と、本物の一時設定ファイルのフィクスチャを使っており、スタブではない。これらのテストは HYDRA-UMC-SERVER のインスタンスを模擬しているが、`status`、`robots`、`doctor`（ログインを含む）は本物の HYDRA-UMC-SERVER プロセスに対しても実行している。`config apply` は `--dry-run` なしで実行すると、成功を装うのではなく正直に `ExitNotImplemented` の終了コードを返す。呼び出すはずのフリート書き込みエンドポイントが HYDRA-UMC-SERVER にまだ存在しないためだ。`flash-all` と `deploy`（`flashall.go`、`deploy.go`）も本物の Go コードだが、偽サーバーと偽アップデーターに対してしか試験しておらず、これらで基板を書き込んだことも機器に展開したこともない。CAN とセンサーの診断スイートは純粋な構想であり、下記では「planned」と記されている通り `src/` には一切存在せず、スタブ関数すらない。これまでに実際に出荷されたものの詳細は `CHANGELOG.md` を参照。

---

> **安全性とセキュリティの現状:** このエコシステムは認証された安全システムではありません。ハードウェアの E-STOP 経路、ファームウェアが強制する制限やインターロックはまだありません。動作コマンドで実機が動いたのは 3D プリンターとピックアンドプレース機だけで(CNC やレーザーは未実施)、ここでの停止はいずれも安全機能ではありません。ファームウェアイメージは CRC-32 と Ed25519 署名で検査し、リリースビルドは公開済みの開発用鍵を拒否します(リレーの先の URTC のブートローダーは共有鍵を使わなくなりました。メイン基板が公開鍵の表に対して Ed25519 のレコードを検証し、拡張ボードはメイン基板がそのイメージ自体を確認した場合にだけイメージをインストールします)。TLS と相互 TLS は任意で、既定では無効です。独自基板はまだ実装も試験もされていません。ここに書かれた内容を人の安全のために頼る前に、[セキュリティベースライン](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md)と[脅威モデル](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md)をお読みください。

---

## 📋 ひと目で

| | |
|---|---|
| バージョン | `0.2.5` |
| 成熟度 | 機能する |
| テスト | 320 (`go test ./...`) |
| 技術 | Go / standard-library flag handling |
| 対象 | 利用者の PC |
| 実機での確認 | シミュレーションのみ：エミュレーター、模擬部品、シミュレーターで試験済み。このバージョンについて実機での動作記録はありません |

**移動：** [概要](#-概要) · [アーキテクチャ](#-アーキテクチャ) · [セキュリティと安全](#-セキュリティと安全) · [設定](#-設定) · [クイックスタート](#-クイックスタート) · [テスト](#-テスト) · [トラブルシューティング](#-トラブルシューティング) · [リポジトリの構成](#-リポジトリの構成) · [関連プロジェクト](#-関連プロジェクト)

## 🚦 プロジェクトの状況

各行はこのリポジトリの一部分で、信号は今日どこまで進んでいるかを示します。計画ではなく、リポジトリが示せるもの（テスト、ビルド、実行）に基づいて書かれています。

🟢 完了・検証済み · 🟡 動作する（既知の制限あり） · 🟠 一部のみ、または未検証 · 🔴 未実装または動作しない

| 領域 | 状態 | ここでの意味 |
|---|---|---|
| ソフトウェア | 🟡 | 主な目的では動作します。足りない点はこの README の正直さの確認に書かれています |
| テスト | 🟢 | 自動テスト 320 件。変更のたびに実行されます |
| 実機 | 🟠 | シミュレーションのみ：エミュレーター、模擬部品、シミュレーターで試験済み。このバージョンについて実機での動作記録はありません |
| 連携 | 🟠 | メッセージとルートは SDK の共通契約に照らして検証されていますが、実機と一緒に動かしたことはありません |
| デプロイ | 🟠 | リリースとして公開されています。新しい環境へのインストールは文書化されていますが記録はありません |
| ドキュメント | 🟢 | 8 言語の README。変更のたびにマニフェストと照合されます |

## 🎯 概要

**HYDRA-UMC-TOOL-CLI** は、HYDRA-UMC エコシステムの開発者およびシステム
管理者向けの十徳ナイフです。HYDRA-UMC デプロイメントを照会、更新、
監査するためのコマンドラインツールを提供する、単一の静的な Go バイナリ
です。

長期的な目標は、ターミナルまたは CI/CD パイプラインから直接、大規模な
ミッションのデプロイ、並列ファームウェア更新（CAN-OTA）、そして詳細な
システム診断を行うことです。今日の時点では、他のすべての機能が基盤と
する実際に動作する基礎——バージョンレポートと HYDRA-UMC-SERVER に対する
ライブ HTTP クライアント——が提供されています。

### 主な機能：
* 🔏 **署名されたリリースバイナリ（`hydra-sign`）。** `go run ./src/cmd/hydra-sign sign --key 秘密鍵.pem ファイル...` は `ファイル.sha256`（`sha256sum` 形式）と `ファイル.sig`（ファイル内容に対する Ed25519 署名、base64）を書き出します。`verify --pub 公開鍵.pem ファイル...` は両方を検証し、公開鍵だけを必要とします。秘密鍵は指定されたファイルからのみ読み込まれ、表示もコピーもされません。`pubkey --key 秘密鍵.pem` は公開鍵の半分を表示します。テストにはテスト用に作った鍵を使います。どの鍵でリリースに署名するかはリリース手順が決めます。 リリース手順では、公開するすべてのバイナリに HYDRA のリリース鍵で署名し、`.sha256` と `.sig` を添付します。ビルドスクリプトは、バイナリが報告するバージョンをプロジェクトのマニフェストから設定します。
* ✅ **`hydra-cli version`** — CLI 自身の名前とバージョンを表示します。*（実装済み）*
* ✅ **`hydra-cli status [--server URL] [--config PATH]`** — 実行中の HYDRA-UMC-SERVER の `GET /api/hydra-info` を照会し、報告されたアイデンティティを表示します。*（実装済み）*
* ✅ **`hydra-cli robots [--server URL] [--config PATH] [--json]`** — 実行中の HYDRA-UMC-SERVER の `GET /api/settings` を照会し、実際のコントローラー/ロボット一覧（名前、オンライン状態、モデル、役割）を表示します。*（実装済み）*
* ✅ **`hydra-cli claims`、`claim <robot>`、`release <robot>`** — どのロボットを誰が予約しているかを一覧表示し（`GET /api/claims`）、ロボットの予約と解放を行います。予約はあなたのアカウントと、このプログラムのコントローラーID（`--controller-id`、`HYDRA_CLI_CONTROLLER_ID`、既定は `hydra-cli-<host>`）に属し、すべてのリクエストと一緒に送られます。拒否（別アカウント、別コントローラー、コントローラーID必須、ジョグ未アーム）は区別され、終了コード `8` で終わります。*（実装済み）*
* ✅ **`hydra-cli limits [--robot ID]`、`jog-arm <robot> <on|off>`、`jog <robot> <軸> <量> [--absolute]`** — サーバーが保持する安全上限を読み取り、ジョグのアーム/解除（サーバーが要求する場合のみ必要）と1軸の移動を行います。ロボットのモデルの上限を超えるステップは送信前に拒否され、上限を読めない場合は何も送られません。サーバーの警告も表示されます。*（実装済み）*
* ✅ **`hydra-cli robot <robot>`、`table <robot> <x> <y> [--rz N] [--relative]`、`audit [--limit N] [--type T] [--robot ID] [--verify] [--export FILE]`** — `robot` はロボット 1 台をリビジョン付きで読み取ります。`table` は XY テーブルを 1 回のアトミックなリクエストで動かします(送信前にモデルの上限と照合し、サーバーは全部適用するか何も適用しません)。`audit`(管理者のみ)は追記専用の監査記録を読み、受け取った行の SHA-256 ハッシュのチェーンを確認し(壊れていれば終了コード 8)、`--verify` ではサーバーに記録全体を確認させます。`--export FILE` は保存されているままの行を保存します。`claim`、`release`、`jog`、`table` は `--if-match REVISION`(または `current`)も受け付けます。そのリビジョン以降にロボットが変更されていれば、サーバーは終了コード 8 で書き込みを拒否し、何も適用されません。予約の WebSocket 通知は CLI では使いません(1 つのコマンドを実行して終了するため)。
* ✅ **`hydra-cli doctor [--server URL] [--config PATH] [--json]`** — 読み取り専用のサーバー契約診断：`/api/hydra-info` と `/api/settings` を検証し、公開されたコントローラー/ロボット数を一覧と照合します。コマンド送信やハードウェアの検査は行いません。`--json` を付けるとテキスト行の代わりに、チェックごとの `checkId`/`severity`/`status` を含む構造化レポートを出力します(スクリプト向け、詳細は [docs/DOCTOR.md](docs/DOCTOR.md))。*（実装済み）*
* 🔐 **セッション、安全な認証情報、フリート向けコマンド:** `login`/`logout` は自分だけが読めるファイルにセッションを保存します(実行のたびにログインしません)。パスワードやトークンは、`HYDRA_CLI_ALLOW_INSECURE=1` がない限り、他のマシンへの平文 http では拒否され、`HYDRA_CLI_CA_FILE` でプライベート CA を信頼できます。`scan`、`fleet doctor`、`stop`、`stop-all --yes`、`metrics`、`manifest validate` が追加されました。[`docs/CLI_REFERENCE.md`](docs/CLI_REFERENCE.md) を参照。
* 🧾 **`--json`、シェル補完、読み取り専用ビュー：** データを出力するすべてのコマンドは `--json` で JSON としても出力します（動作を行うコマンドでは `schema_version`、`command`、`ok` とコマンド固有のフィールドを持つ 1 つのオブジェクト。テキスト出力は既定のままで変わりません）。`completion <bash|zsh|fish|powershell>` はコマンド表から生成され、コマンド、サブコマンド、オプション、閉じた値を補完します。`connections`、`liveness`、`ecosystem-health` はサーバーからクライアントとサインイン履歴、各ロボットの生存信号、サービスの健全性を読み取り、`plan-simulate` はセマンティックプランナーのドライランでプランを検査します（何も実行されません。プランが拒否されると終了コード 8）。各応答は出力前に契約と照合され、形式が不正な応答は出力なしのエラーになります。[`docs/CLI_REFERENCE.md`](docs/CLI_REFERENCE.md) を参照してください。
* サーバーから届いて表示されるテキスト(エラーメッセージ、名前、バージョン)はすべて、共有の機密マスキングも通ります。応答に含まれるトークン、`password=` の値、bearer ヘッダーが端末に出ることはありません(他のプロジェクトと同じベクター)。
* ✅ **`hydra-cli completion <bash|zsh>`** — シェル用のタブ補完スクリプトを出力します。 *（実装済み）*
* ✅ **実際に安定した終了コード契約** — `0` 正常、`1` 一般エラー、`2` 使用方法エラー、`3` 設定エラー、`4` ネットワークエラー、`5` サーバーエラー、`6` 未実装、`7` 認証が必要、または拒否。各コマンドは単なる `exit 1` の代わりにこの契約を通じて自身の失敗を分類するため、この CLI をラップするスクリプトは*失敗の理由*に応じて分岐できます。*（実装済み）*
* ✅ **`hydra-cli config validate --config PATH`** — ローカルの設定ファイル（サーバー URL、リクエストタイムアウト）を読み込み、スキーマ検証します。*（実装済み）*
* ✅ **`hydra-cli config apply --config PATH [--dry-run]`** — `--dry-run` は実際の検証パスをエンドツーエンドで証明し、送信される内容を正確に表示します。指定しない場合は、実際にはまだライブのフリート書き込みエンドポイントが存在しないため、正直に「未実装」を返します。*（実装済み、dry-run のみ）*
* ✅ **`status`/`robots`/`doctor`/`shell` の `--config PATH`** — 同じ検証済みファイルの `server`/`timeoutSec` が、`config validate`/`apply` だけでなく、あらゆるライブコマンドの実際の HTTP 接続先とリクエストタイムアウトを左右するようになりました。両方指定された場合は引き続き `--server` が優先されます。*（実装済み）*
* ✅ **`hydra-cli shell [--server URL] [--config PATH]`** — 対話型 REPL:プロセスを再起動せずに、上記のいずれのコマンドも同じサーバーに対して繰り返し実行できます。単発実行と全く同じコマンドテーブルを介して処理されるため、シェルと単発実行の挙動が食い違うことはありません。`exit`/`quit`/Ctrl-D で終了。*（実装済み）*
* ✅ **`hydra-cli help` / `--help`** — 完全なコマンド使用方法。*（実装済み）*
* ✅ **`hydra-cli deploy`** — アップデーター（`deploy-plan`）を通して機器に必要なものを表示し、`--apply --yes` で展開します。署名の確認、ヘルスチェック、巻き戻しはアップデーターが担います。*（実装済み；偽アップデーターでのみ試験）*
* ✅ **`hydra-cli flash-all`** — 署名済みイメージをスロット 0〜7 の基板に 1 枚ずつ送ります（`--dry-run`、確認、最初の失敗で停止）。*（実装済み；偽サーバーでのみ試験）* `--keep-going` を付けても、応答しなかったボード（状態は `unknown`、書き込み中の可能性があります）の後では止まります。`--keep-going-after-timeout` も指定した場合は続行します。
* 🚧 **CAN とセンサーの診断スイート（上の `audit` コマンドは監査記録を読むもので、これではない）** — CAN バスの健全性とセンサー検証のための自動診断スイート。*（計画中）*

## 🧩 HYDRA-UMC での役割

**HYDRA-UMC-TOOL-CLI** は `hydra-cli` です。共有ライブラリに依存しない 1 つの Go バイナリで、`HYDRA-UMC-SERVER` と通信します。状態、ロボット、制限、サーバーを診断する doctor、ジョグとソフトウェア停止、プライベートネットワークのスキャン、フリート確認、マニフェストと設定ファイルの検証、対話シェルを備えます。リリースバイナリに署名して検証する `hydra-sign` も含みます。

> **プラットフォーム：** この README の「CM5」は、現在動作している試験用ベンチを指します。HYDRA-UMC の目標プラットフォームは NVIDIA Jetson Orin NX 16 GB ですが、これは製作も試験もされていない設計です。

## 🏛️ アーキテクチャ

<p align="center">
  <img src="images/architecture.svg" alt="HYDRA-UMC-TOOL-CLI architecture" width="100%">
</p>

<details>
<summary>図のテキスト版（Mermaid）</summary>

```mermaid
flowchart LR
    USER["Developer / DevOps"] --> CLI["HYDRA-UMC-TOOL-CLI"]
    CLI -- HTTP --> SERVER["HYDRA-UMC-SERVER (/api/hydra-info)"]
    SERVER -- Fleet State --> CLI
    CLI -- Result --> USER
    CLI -- "config validate / apply --dry-run" --> CONFIG["Config file"]
    CLI -- "completion" --> SHELL["bash / zsh"]
```

</details>

### アーキテクチャと設計上の決定

* **`src/` がフラットなレイアウトではなく `cmd/hydra-cli/` サブパスを持つ理由。** 標準的な Go CLI の慣例（`cmd/<binary-name>/` エントリポイント、CLI が単一コマンドを超えて成長した際の将来の `internal/`/`pkg/` パッケージのための余地）に従っています——これはこのエコシステム独自の発明ではなく、マルチコマンド CLI に対する Go コミュニティ全体の慣例です。
* **HYDRA-UMC-SERVER 自身の REST API に直接スクリプトを書くのではなく、CLI を採用した理由。** フリート規模の操作（1 台だけでなく多数の CM5 にわたるインストール/更新）には、リトライ、並列性、一貫した UX といった、その場しのぎの curl スクリプトでは提供できない真のオーケストレーションが必要です。これは、後に HYDRA-UMC-UPDATER がエコシステムチェックアウトのレベルで適用するのと同じ理由です。
* **エコシステムの他の部分との関係。** URTC-FLASHER と URTC-TESTER がそれぞれ 1 枚の基板に対して行っていることを、フリート規模で行います——単一基板自身のファームウェアではなく、フリート全体にわたる複数の HYDRA-UMC-SERVER インスタンスを管理します。
* **`robots` が新しいエンドポイントではなく `GET /api/settings` を読み取る理由。** そのエンドポイントはすでにコントローラー/ロボットの完全な一覧を持っており、すでに、ログイン済みのアカウントを必要とする実際の読み取り操作です（HYDRA-UMC-SERVER 自身の `src/server.ts` を参照。CLI は `HYDRA_CLI_USER`/`HYDRA_CLI_PASSWORD` でログインするか、`HYDRA_CLI_TOKEN` を送ります）——`robots` はすでに提供されている契約に対する実際のクライアントであり、新たなサーバー側の作業ではありません。`doctor` は同じ読み取りを `/api/hydra-info` と組み合わせ、新しいエンドポイントを追加せずに不整合な公開フリート数を検出します。`flash-all` は新しいエンドポイントを必要としません（既存の 1 枚書き込み用ルートを通して、同じ署名済みイメージをスロット 0〜7 に順に送ります）。`deploy` も新しいルートではなくアップデーター経由です。本当に新しいエンドポイントが必要になるのはハードウェア向けの `audit` だけです。
* **`doctor` が明示的に読み取り専用である理由。** 契約チェックはハードウェアがない段階でも有用で、CI でも安全です。報告するのは HTTP/JSON/数の整合性だけであり、機器を操作したり、CAN、アクチュエータ、センサー、カメラ、Hailo、CM5、安全性の健全性を主張したりしません。
* **`--dry-run` を指定しない `config apply` が、黙って何もしない代わりに「未実装」を返す理由。** これが呼び出すはずの HYDRA-UMC-SERVER 上のライブ書き込みエンドポイントは、実際にはまだ存在しません——専用の `ExitNotImplemented` 終了コードは、呼び出し元に「これは本物のギャップであり、バグではない」ことを伝えます。誤解を招くような、成功したように見える無操作にはしません。
* **すべてのコマンドのエラーが、場当たり的な `os.Exit` 呼び出しではなく、単一の `CliError`/`ExitCode` 型を通じて流れるようになった理由。** 安定した、文書化された終了コード契約は、コードを割り当てる場所が一つしかない場合にのみ安定を保てます——`exitCodeFor()`（`exitcode.go`）がその場所であり、各コマンド関数は自ら `os.Exit` を呼び出す代わりに、慣用的でラップ可能な `error` 値を返し続けます。

## 🖼️ スクリーンショット

テストベンチで架空のサンプルデータを使って撮影したもので、実際の設備は接続されていません。

<p align="center">
  <img src="images/screenshots/status.png" alt="ステータスと診断" width="100%">
</p>

<p align="center"><em>同じコンピューター上のテストサーバーに対する `status` と `doctor`。</em></p>

## 🔒 セキュリティと安全

| 脅威 | 防御 | 場所 |
|---|---|---|
| プロセス一覧やシェル履歴に残るパスワードやトークン | 認証情報は環境変数（`HYDRA_CLI_TOKEN`、または `HYDRA_CLI_USER` と `HYDRA_CLI_PASSWORD`）か保存済みセッションから取り、オプションでは受け取りません | `auth.go` |
| 他のユーザーに読まれる、または書きかけの保存済みセッション | ファイルはモード 0600 の一時ファイルに書かれて元のファイルの上に名前変更され、フォルダーはモード 0700 で作られます | `session.go` |
| 別のマシンへ平文で送られる認証情報 | `HYDRA_CLI_ALLOW_INSECURE=1` でない限り、他のマシンへの平文 `http://` では拒否されます。`HYDRA_CLI_CA_FILE` は `https://` のプライベート認証局を信頼します | `transport.go` |
| インターネットへ出てしまうスキャン、または誤った stop-all | `scan` は `--allow-public-range` が無い限りプライベートネットワークに留まり、既定では最大 1024 アドレスです。`stop-all` には `--yes` が必要です | `fleet.go`, `emergency.go` |

**絶対にしないこと：** 非常停止の代わりになること。`stop` と `stop-all` はサーバー、ネットワーク、ログインを必要とするソフトウェア命令で、機械を止めるのはセルの物理的な非常停止です。

## ⚙️ 設定

| 変数 | 既定値 | 設定する内容 |
|---|---|---|
| `HYDRA_CLI_SERVER` / `--server` | `http://localhost:3000` | 通信先のサーバー |
| `HYDRA_CLI_TIMEOUT_SEC` / `--timeout` | `5` | 各リクエストに許す秒数（1〜3600） |
| `HYDRA_CLI_TOKEN` | なし | サーバーが発行済みの Bearer トークン |
| `HYDRA_CLI_USER`, `HYDRA_CLI_PASSWORD` | なし | その実行のために CLI がログインします。両方ある場合はトークンが優先されます |
| `HYDRA_CLI_ALLOW_INSECURE` | `0` | `1` で他のマシンへの平文 http での認証情報送信を許可 |
| `HYDRA_CLI_CA_FILE` | なし | https で信頼するプライベート認証局の PEM ファイル |
| `HYDRA_CLI_TOKEN_FILE` | 保存されたセッション | `hydra-cli login` がトークンとリフレッシュトークンを保存するファイル（ユーザーだけが読めます。設定ファイルの `tokenFile` でも指定可。既定はユーザー設定ディレクトリの `hydra-cli/session.json`）。`hydra-cli logout` はリフレッシュトークンを失効させてファイルを削除します |

## 🚀 クイックスタート

Go 1.24 以上が必要です。

```bash
./build.sh  # Linux, macOS (build.bat on Windows)
./run.sh status --server http://192.168.1.50:3000
./run.sh doctor
./run.sh config validate --config hydra-cli.json
./run.sh help
```

## 🧪 テスト

`cd src && go test ./...` で自動テスト 320 件を実行します。 ハードウェアも、このマシンの外にあるものも必要ありません。

CI は `HYDRA_UMC_CI=1 python tools/ci_validate.py` を実行し、マニフェスト、文書、8 つの README、図を検査します。

## 🏗️ ビルドとリリース

Go >= 1.24 が必要です。

```bash
# Linux/macOS
./build.sh
./run.sh version
./run.sh status --server http://localhost:3000
./run.sh robots --server http://localhost:3000
./run.sh doctor --server http://localhost:3000
./run.sh config validate --config ./hydra-cli.json
./run.sh config apply --config ./hydra-cli.json --dry-run
echo $?   # 0=正常 2=使用方法 3=設定 4=ネットワーク 5=サーバー 6=未実装 7=認証

# Windows
build.bat
run.bat version
run.bat status --server http://localhost:3000
run.bat robots --server http://localhost:3000
run.bat doctor --server http://localhost:3000
run.bat config validate --config .\hydra-cli.json
run.bat config apply --config .\hydra-cli.json --dry-run
```

`robots` と `doctor` は `/api/settings` を読み取りますが、HYDRA-UMC-SERVER はこれをログイン済みのアカウントにしか渡しません（管理者は完全な設定を、他のロールは秘密を伏せたコピーを見ます）。CLI への認証情報は環境変数で渡します。オプションでは渡しません（プロセス一覧やシェル履歴に残らないようにするため）。`HYDRA_CLI_TOKEN`（サーバーがすでに発行した Bearer トークン）、または `HYDRA_CLI_USER` と `HYDRA_CLI_PASSWORD`（CLI がその実行のために `POST /api/login` でログインします。両方ある場合はトークンが優先されます）。どちらもない場合、コマンドはコード `7` で終了し、設定すべき変数を示します。`status` と `doctor` の最初のリクエストは公開の `/api/hydra-info` を使い、認証情報を送ることはありません。レスポンスは 4 MiB まで読み取ります。

`build` はバージョンを変更せず（`src/cmd/hydra-cli/version.go`）、
実際のテストスイートを実行し（`go vet` + `go test`）、`src/` 内の Go
モジュールを `build/hydra-cli(.exe)` としてコンパイルし、検証のために
一度 `version` を実行します - その後、`linux/amd64`、`linux/arm64`
（CM5自身のアーキテクチャ）、`windows/amd64`、`darwin/amd64`、
`darwin/arm64` 向けに実際のリリースをクロスコンパイルし、
`build/release/` に出力、実際の `SHA256SUMS` チェックサムファイルも
添えます。`run` はコンパイル済みバイナリを再度実行
し、すべての引数を転送します——実行中の `HYDRA-UMC-SERVER` インスタンス
に対して `run doctor` を試してみてください。Doctor は安全な読み取り専用のエンドポイント契約チェックです。詳細は [docs/DOCTOR.md](docs/DOCTOR.md) を参照してください。

## 🩺 トラブルシューティング

| 表示 | 原因 | 対処 |
|---|---|---|
| exit code 7 | コマンドにログインが必要だが認証情報が無い、またはサーバーに拒否された | `HYDRA_CLI_TOKEN`、または `HYDRA_CLI_USER` と `HYDRA_CLI_PASSWORD` を設定するか、`login` を実行します |
| exit code 4 | サーバーにまったく到達できなかった | アドレス（`--server`、設定ファイル、`HYDRA_CLI_SERVER`）を確認し、`doctor` を実行します |
| exit code 2 | 未知のコマンド、引数の不足、または値の無いオプション | `help` を実行します。黙って無視されるものはありません |

## 📂 リポジトリの構成

<p align="center">
  <img src="images/repository-structure.svg" alt="Repository structure of HYDRA-UMC-TOOL-CLI" width="100%">
</p>

<details>
<summary>ツリーのテキスト版</summary>

```text
HYDRA-UMC-TOOL-CLI/
├── tools/                      ソースコード
│   ├── build_test.py           バージョンを増やさないビルドチェック
│   ├── ci_validate.py          CI が使用するマニフェスト/CHANGELOG/ドキュメント検証
│   ├── _doc_policy.py          ファミリー共通のドキュメント規則 (HYDRA-UMC-SDK のコピーで、同期を維持)
│   ├── _readme_parity.py       8つの README が同じ構造であることの検査 (HYDRA-UMC-SDK のコピーで、同期を維持)
│   └── hydra_project_tool.py   すべてのリポジトリで共通のコマンド: validate、test、ci、version、status、bump
├── src/                        Go モジュール
├── docs/                       ドキュメント：CLI_REFERENCE.md と DOCTOR.md
├── images/                     README のバナーとスクリーンショット
├── .github/                    CI ワークフローと Issue テンプレート
├── bump_version.py             明示的なバージョン更新
├── bump_manifest_version.py    hydra-umc.project.json のバージョンをネイティブ版と同期(--sync)
├── build.sh / build.bat        検証してビルド（ビルドはバージョンを変更しない）
├── run.sh / run.bat            実際の実行：コンパイル済みバイナリを実行
├── CHANGELOG.md                各バージョンの変更点
├── build-test.sh               変更を伴わないビルド確認
├── hydra-umc.project.json      マニフェスト：バージョン、成熟度、ファミリー
└── test.sh                     テストを実行
```

</details>

## 🗺️ ロードマップと既知の制限

`deploy` と `flash-all` は作られていますが、偽アップデーターと偽サーバーに対してしか試験していません。`flash-all` は既存の 1 枚書き込み用ルートを通して署名済みイメージをスロット 0〜7 に送り、`deploy` はアップデーター経由です。どちらも基板や機器には触れていません。CAN とセンサーの診断スイートはテスト対象の CAN バスを必要とします（`audit` 自体は存在し、監査記録を読みます）。 `config apply` は存在しない艦隊書き込みエンドポイントに対する正直な代替で、終了コード 6 を返します。

## 🌍 言語

この README とリポジトリの文書は、英語・スペイン語・ドイツ語・フランス語・イタリア語・日本語・中国語・ポルトガル語（ポルトガル）の 8 言語で提供されています。8 つのファイルは同時に書かれ、同じ節と同じリンクを持つことを CI が確認します。 このリポジトリには独自の画面もメッセージカタログもないため、翻訳すべきインターフェース文字列はありません。

## 🔗 関連プロジェクト

本プロジェクトは、同じ作者(JuanenRac / Electro Hobby 3D)による HYDRA-UMC ロボティクスエコシステムの一部です。リクエストが実はこの中のどれかについてのものである可能性があるため、知っておく価値があります。

**直接関連**
- **[HYDRA-UMC-SERVER](https://github.com/JuanenRac/HYDRA-UMC-SERVER)** — すべての制御クライアントが実際に通信する、本物のヘッドレスバックエンド(REST/WebSocket) ——本 CLI がフリート規模で管理するバックエンド。
- **[URTC-FLASHER](https://github.com/JuanenRac/URTC-FLASHER)** — URTC 基板用のデスクトップ GUI 書き込みツール、CAN-OTA およびフルチップ SWD/JTAG ——本ツールが計画するフリート規模の CAN-OTA デプロイは、URTC-FLASHER が 1 枚の基板に対して行うことを、多数の基板に対して行う。
- **[URTC-TESTER](https://github.com/JuanenRac/URTC-TESTER)** — URTC 基板向けのデスクトップ CAN バスライブ診断ツール、ツールプロファイルごとに 1 パネル ——本ツールが計画するフリート規模の診断は、URTC-TESTER が 1 枚の基板に対して行うことを、多数の基板に対して行う。

**エコシステムの他のプロジェクト**

*コアハードウェア&プラットフォーム*
- **[HYDRA-UMC](https://github.com/JuanenRac/HYDRA-UMC)** — ロボットアームのマザーボードの設計——NVIDIA Jetson Orin NX ホスト + デュアルコア STM32H757(CM5 はパイロット試験台として残る)、CAN-OTA/SPI-OTA 経由で最大 8 本のツールアームを統括することを目指す(ファームウェアは初期段階で、実装済みの基板はまだない)。
- **[HYDRA-UMC-OS](https://github.com/JuanenRac/HYDRA-UMC-OS)** — CM5 向けの再現可能な Raspberry Pi OS プロダクト層——読み取り専用エージェント、検証済み設定/プロファイル、WiFi 初回接続プロビジョニング。
- **[HYDRA-UMC-SDK](https://github.com/JuanenRac/HYDRA-UMC-SDK)** — すべてのブリッジが自身のコマンドを検証する共有 JSON-Schema 契約とソフトウェアのジョブゲート境界(認証済みの安全機能ではない)。
- **[HYDRA-UMC-CONNECTOR-HUB](https://github.com/JuanenRac/HYDRA-UMC-CONNECTOR-HUB)** — 外部マシン用コネクタのための宣言的アダプターマニフェストのレジストリとバリデーター。SDK 自身の契約という発想を外部マシンにまで拡張し、産業用ゲートウェイ系のプロジェクトを置き換えることはありません。

*コアバックエンド&クライアント*
- **[HYDRA-UMC-STUDIO](https://github.com/JuanenRac/HYDRA-UMC-STUDIO)** — リアルタイムのマルチロボット 3D 可視化を備えたウェブ制御ダッシュボード。
- **[HYDRA-UMC-SUITE](https://github.com/JuanenRac/HYDRA-UMC-SUITE)** — 複数のサーバーを同時に扱えるデスクトップ(PySide6)スウォームコマンドセンター、スタンドアロン実行ファイルとしてパッケージ化。
- **[HYDRA-UMC-ANDROID-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-ANDROID-CONTROL)** — 生体認証ログインとペアリングされた Wear OS コンパニオンを備えたネイティブ Android 制御アプリ。
- **[HYDRA-UMC-IOS-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-IOS-CONTROL)** — リアルタイム WebSocket 同期を備えた iOS/iPadOS 制御アプリ(SwiftUI)。
- **[HYDRA-UMC-DSI](https://github.com/JuanenRac/HYDRA-UMC-DSI)** — 本体搭載の 7 インチ DSI タッチスクリーン向けネイティブタッチ UI、CM5 自体に組み込み。
- **[HYDRA-UMC-EDITOR-URDF](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-URDF)** — 完成したモデルを STUDIO 自身のカタログへ送信するデスクトップ用グラフィカル URDF 作成/編集ツール。
- **[HYDRA-UMC-EDITOR-STL](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-STL)** — HYDRA-UMC-EDITOR-URDF も編集する同じモデルカタログ内で、実在するパーツを変換/置換/削除/追加するデスクトップ STL モデルエディタ。
- **[HYDRA-UMC-BRIDGE-AMR](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-AMR)** — VDA 5050 MQTT パブリッシャーによる AGV/AMR フリートの調整境界(エミュレートしたフリートに対してのみテスト済み)。
- **[HYDRA-UMC-BRIDGE-CNC](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-CNC)** — GRBL ステータス/制御バイトへのアクセスを持つ、CNC セルの高レベルコーディネーター(エミュレーターに対してのみテスト済み)。
- **[HYDRA-UMC-BRIDGE-DROIDS](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-DROIDS)** — Boston Dynamics Spot コマンド送信機能を持つ、脚型/ヒューマノイドドロイドの調整境界(エミュレーターに対してのみテスト済み)。
- **[HYDRA-UMC-BRIDGE-LASER](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-LASER)** — キー/筐体/インターロックの GPIO 信号 3 系統を読み取るレーザーセルのコーディネーター(模擬チップに対してのみテスト済み。レーザーの武装や発射はできない)。
- **[HYDRA-UMC-BRIDGE-OPENPNP](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-OPENPNP)** — OpenPnP ピックアンドプレースの基板フローを安全に統括する高レベルコーディネーター。
- **[HYDRA-UMC-BRIDGE-PRINTER3D](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-PRINTER3D)** — 実際にゲート制御されたジョブコマンドを持つ、Moonraker/Klipper 3D プリンター向けの安全な調整境界。
- **[HYDRA-UMC-BRIDGE-ROS2](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-ROS2)** — 遅延インポートの rclpy ROS 2 トランスポートを持つコーディネーター(ROS 2 環境ではまだ実行していない)。
- **[HYDRA-UMC-BRIDGE-UAV](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-UAV)** — MAVLink コマンド送信機能を持つ、カメラ搭載 UAV の調整境界(エミュレーターに対してのみテスト済み)。

*URTC ツールプラットフォーム*
- **[URTC](https://github.com/JuanenRac/URTC)** — 物理的な Universal Robot Tool Controller 基板向けファームウェア、CAN バス経由の 25 以上のツールプロファイル。
- **[URTC-WEB-STUDIO](https://github.com/JuanenRac/URTC-WEB-STUDIO)** — Web Serial API を使ったブラウザベースの URTC-TESTER の代替、ローカルインストール不要。
- **[URTC-GATEWAY](https://github.com/JuanenRac/URTC-GATEWAY)** — URTC の CAN バスの前に置くゲートウェイ：許可する識別子のリスト、レート制限、セッション鍵。コンピューター上でテスト済みで、実際のバスではまだ試していません。

*ビジョン AI ノード(Hailo-8)*
- **[HYDRA-UMC-VISION-NODE](https://github.com/JuanenRac/HYDRA-UMC-VISION-NODE)** — Hailo-8 ビジョンパイプラインの統合ハブ、段階ごとの実際のハードウェア準備状況チェック付き。
- **[HYDRA-UMC-DETECTION-HEF](https://github.com/JuanenRac/HYDRA-UMC-DETECTION-HEF)** — Hailo アーキテクチャ/チェックサムによる安全読み込み検証を備えた、実際のコンパイル済みモデルレジストリ。
- **[HYDRA-UMC-VISION-STREAMER](https://github.com/JuanenRac/HYDRA-UMC-VISION-STREAMER)** — 実際の HailoRT 統合境界を持つ、実際の GStreamer パイプライン + MediaMTX 設定生成器。
- **[HYDRA-UMC-VISUAL-SERVOING-API](https://github.com/JuanenRac/HYDRA-UMC-VISUAL-SERVOING-API)** — ゾーン状態を条件に承認する Position-Based Visual Servoing 補正則。カメラによる姿勢推定はまだない。
- **[HYDRA-UMC-SAFETY-ZONES](https://github.com/JuanenRac/HYDRA-UMC-SAFETY-ZONES)** — ファイルから物体位置を受け取る、ゾーン侵入・キャリブレーション鮮度・E-STOP 要求の v0 ロジック。検出器は接続されておらず、物理 E-STOP もまだ配線されていない。

*コグニティブ AI ノード(Hailo-10)*
- **[HYDRA-UMC-COGNITIVE-NODE](https://github.com/JuanenRac/HYDRA-UMC-COGNITIVE-NODE)** — Hailo-10 コグニティブパイプライン(LLM/VLA/音声オーケストレーション)の統合ハブ。
- **[HYDRA-UMC-VLA-ENGINE](https://github.com/JuanenRac/HYDRA-UMC-VLA-ENGINE)** — Vision-Language-Action モデル向けの、実際のアクショントークンのエンコード/デコードと軌道生成。
- **[HYDRA-UMC-VOICE-UI](https://github.com/JuanenRac/HYDRA-UMC-VOICE-UI)** — 確認ゲート付きの限定的な Watch リレーを備えた、実際の音声フロントエンド(VAD + 意図解析)。
- **[HYDRA-UMC-SEMANTIC-PLANNER](https://github.com/JuanenRac/HYDRA-UMC-SEMANTIC-PLANNER)** — MCU エラーコードに対する、実際のルールベースのタスク分解と意味的エラー復旧。
- **[HYDRA-UMC-DOCS-QA](https://github.com/JuanenRac/HYDRA-UMC-DOCS-QA)** — このエコシステム自身の Markdown ドキュメントに対する、標準ライブラリのみの実際の TF-IDF 文書検索。
- **[HYDRA-UMC-LOCAL-TECHNICIAN](https://github.com/JuanenRac/HYDRA-UMC-LOCAL-TECHNICIAN)** — エコシステム自身のための、ローカルでポリシーゲート付きのAIメンテナンス技術者 — 観察、診断し、修正を提案する;最上位の2つのリスクレベルは意図的にまだ実装されていない。

*オーケストレーション&スウォーム*
- **[HYDRA-UMC-ORCHESTRATOR](https://github.com/JuanenRac/HYDRA-UMC-ORCHESTRATOR)** — 実際の gRPC/Protobuf ヘルスレポート契約とミッションステートマシンを持つ統合ハブ。
- **[HYDRA-UMC-JOB-DISPATCHER](https://github.com/JuanenRac/HYDRA-UMC-JOB-DISPATCHER)** — 実際の HTTP API 上に構築された、優先度ベースの実際のジョブキュー(重複排除付き)。
- **[HYDRA-UMC-NODE-HEALING](https://github.com/JuanenRac/HYDRA-UMC-NODE-HEALING)** — リトライ/バックオフとアイデンティティ不一致検出を備えた、実際の gRPC ベースのフリートヘルスウォッチドッグ。
- **[HYDRA-UMC-PATH-PLANNER-3D](https://github.com/JuanenRac/HYDRA-UMC-PATH-PLANNER-3D)** — 実際の障害物/ワークスペース衝突検証を備えた、実際の RRT ベースの 3D 経路プランナー。
- **[HYDRA-UMC-SWARM-SYNC](https://github.com/JuanenRac/HYDRA-UMC-SWARM-SYNC)** — 複数セルの収束についてプロパティテストされた、実際の CRDT LWW-Element-Map 状態同期。

*デジタルツイン&シミュレーション*
- **[HYDRA-UMC-TWIN](https://github.com/JuanenRac/HYDRA-UMC-TWIN)** — 実際のバージョン互換性同期契約を持つ、デジタルツインエンジンの統合ハブ。
- **[HYDRA-UMC-HIL-BRIDGE](https://github.com/JuanenRac/HYDRA-UMC-HIL-BRIDGE)** — シミュレーションと実機の間にソフトウェアの衝突インターロックを備えたハードウェア・イン・ザ・ループのルーター(実機なしでテスト済み)。
- **[HYDRA-UMC-PHYSICS-REPLICA](https://github.com/JuanenRac/HYDRA-UMC-PHYSICS-REPLICA)** — 実際の URDF サブセットに対する、実際の順運動学と関節限界検証。
- **[HYDRA-UMC-SYNTHETIC-DATA-GEN](https://github.com/JuanenRac/HYDRA-UMC-SYNTHETIC-DATA-GEN)** — YOLO/COCO アノテーションのエクスポート機能を持つ、実際のプロシージャル 2D シーンジェネレーター。

*データ&分析*
- **[HYDRA-UMC-DATALAKE](https://github.com/JuanenRac/HYDRA-UMC-DATALAKE)** — 実際の取り込み/クエリ HTTP API を備えた、実際の sqlite3 ベースの時系列ストア。
- **[HYDRA-UMC-ANOMALY-DETECTOR](https://github.com/JuanenRac/HYDRA-UMC-ANOMALY-DETECTOR)** — ドリフト監視を備えた、実際の FFT + 統計ベースラインによる異常検知器。
- **[HYDRA-UMC-PRODUCTION-REPORTS](https://github.com/JuanenRac/HYDRA-UMC-PRODUCTION-REPORTS)** — DATALAKE の履歴に対する実際の OEE/稼働率計算、再現可能な CSV エクスポート付き。
- **[HYDRA-UMC-TELEMETRY-COLLECTOR](https://github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR)** — シーケンス重複排除機能を備えた、DATALAKE への実際の CAN/WebSocket 取り込みパイプライン。

*産業用ゲートウェイ*
- **[HYDRA-UMC-GATEWAY-INDUSTRIAL](https://github.com/JuanenRac/HYDRA-UMC-GATEWAY-INDUSTRIAL)** — 実際のコマンド許可リスト/バックプレッシャー層を持つ、産業用プロトコルへ中継する統合ハブ。
- **[HYDRA-UMC-OPCUA-SERVER](https://github.com/JuanenRac/HYDRA-UMC-OPCUA-SERVER)** — 実際のバイナリプロトコルクライアントセッションで検証された、実際の OPC-UA アドレス空間。
- **[HYDRA-UMC-MQTT-BROKER](https://github.com/JuanenRac/HYDRA-UMC-MQTT-BROKER)** — クライアント単位のオプション認証とトピック ACL を備えた、実際の MQTT ブローカー。
- **[HYDRA-UMC-MTCONNECT-ADAPTER](https://github.com/JuanenRac/HYDRA-UMC-MTCONNECT-ADAPTER)** — 縮退モード出力を備えた、実際の MTConnect `/probe` および `/current` XML エンドポイント。

*補完ツール&エコシステム運用*
- **[HYDRA-UMC-DASHBOARD-AI](https://github.com/JuanenRac/HYDRA-UMC-DASHBOARD-AI)** — 誠実な統計フォールバックを備えた、DATALAKE/ANOMALY-DETECTOR 上のスマートサマリーと異常ハイライトパネル。
- **[HYDRA-UMC-WATCH](https://github.com/JuanenRac/HYDRA-UMC-WATCH)** — 触覚アラートのパターンとペアリング済みスマートフォンへの音声リレーを備えた WearOS コンパニオンアプリ(物理的なウォッチではまだ実行していない)。
- **[URTC-SMART-RACK](https://github.com/JuanenRac/URTC-SMART-RACK)** — 実際の工具 ID デコードと Smart Idle 予熱ロジックを備えた、基板搭載ラック用ファームウェア。
- **[URTC-VISION-TOOL](https://github.com/JuanenRac/URTC-VISION-TOOL)** — サーマル/RGB 検査ツールヘッド向けの、ファームウェアと実際の Python ビジョンコンパニオン。
- **[HYDRA-UMC-UPDATER](https://github.com/JuanenRac/HYDRA-UMC-UPDATER)** — このエコシステム内のすべてのリポジトリを検出・クローン・更新する、管理用デスクトップツール。
- **[HYDRA-UMC-OS-REBUILDER](https://github.com/JuanenRac/HYDRA-UMC-OS-REBUILDER)** — エコシステムの最新バージョンをプリロードした、書き込み可能なCM5イメージを構築するWindows/Linuxデスクトップツール。Raspberry Pi Imager方式の初回起動Wi-Fi/ユーザー/SSH設定を備える。
- **[HYDRA-UMC-OPS-AGENT](https://github.com/JuanenRac/HYDRA-UMC-OPS-AGENT)** — 保守インシデントコーディネーター: 低権限のエッジ役割がサニタイズされたインベントリ/ヘルスのスナップショットを収集し、コントロールプレーン役割がそれを読み取り専用でレンダリングして AI プロバイダーに診断の提案を依頼します - パッチを適用することも、何かをデプロイすることも決してありません。
- **[HYDRA-UMC-DEV-SERVER](https://github.com/JuanenRac/HYDRA-UMC-DEV-SERVER)** — 再現可能な開発ホスト（Raspberry Pi 5 / CM5）。エコシステムのソースコードを保管し、永続キューのもとで境界の明確なビルド/テストタスクを実行する。運用中の CM5 とは明確に異なる、開発専用の役割。

## 📚 ドキュメント

さらに読むには：

* [エコシステムのセキュリティ基準](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md)
* [エコシステムの脅威モデル](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md)
* [このリポジトリの変更履歴](CHANGELOG.md)
* [このリポジトリのライセンス](LICENSE.md)

## 🤝 コントリビュートとコミュニティ

* プルリクエストの前に `HYDRA_UMC_CI=1 py -3 tools/ci_validate.py`（または `HYDRA_UMC_CI=1 python3 tools/ci_validate.py`）を実行してください。`CI_VALIDATION=PASS` と表示される必要があります。この確認に `build.sh` や `build.bat` は使わないでください。ビルドは検査ではありません。
* 8 つの README は HYDRA-UMC-DOCS の 1 つのソースから書かれます。手で編集しないでください。ソースを変更し、`tools/make_readmes.py` で書き直します。
* 実行していないことを README に書かないでください。事実であれば「シミュレーションのみ」「実機では未確認」と書きます。
* [CONTRIBUTING.md](CONTRIBUTING.md)、[行動規範](CODE_OF_CONDUCT.md)、[SECURITY.md](SECURITY.md)、[SUPPORT.md](SUPPORT.md) を参照してください。

## 👤 作者

**JuanenRac (Electro Hobby 3D)** · electrohobby3d@gmail.com

## 📜 ライセンス

GPL-3.0-or-later - [LICENSE](LICENSE).
