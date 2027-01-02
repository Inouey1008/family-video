# Testing

[設計書](../architecture.md) の詳細。テストの種類・実行する場所・タイミング。

判断の理由: [ADR-0029](../adr/0029-backend-onion.md) / [ADR-0031](../adr/0031-playwright.md) / [ADR-0003](../adr/0003-support-safari.md) / [ADR-0027](../adr/0027-ci-cd.md) / [ADR-0030](../adr/0030-dev-no-geo-restriction.md)

Go のコードの構成は [Backend](backend.md)、業務の言葉 (集約・不変条件など) は [Domain](domain.md) にある。

## Terms

この文書では、次の言葉を次の意味で使う。

| 用語 | 意味 |
|---|---|
| 手元 | 開発者の Mac |
| フェイク | テストで本物の代わりに使う、メモリの上で動く簡易版の実装。DB (各リポジトリ)・S3・Cognito を差し替える |
| モック | 呼ばれた回数や引数が期待どおりかを確かめる差し替え。この文書では使わない |
| 契約テスト | フェイクと本物 (store) の両方に同じテストを流し、振る舞いが同じことを確かめるテスト |
| 表駆動テスト | 入力と期待する結果の組を表にして、まとめて流すテスト |
| スモーク | デプロイした環境が開けるかだけを、データを書き換えずに確かめる軽いテスト |
| E2E | 本物の環境で、画面の操作を最初から最後まで通して確かめるテスト (End to End) |
| VRT | 画面のスクリーンショットを基準画像と比べ、見た目が変わっていないかを確かめるテスト (Visual Regression Test) |
| 基準画像 | VRT で比べる元になる、正しい見た目のスクリーンショット |
| Chromatic | VRT のサービス。スクリーンショットの撮影・比較と、差分の承認を受け持つ |
| 合成のテストデータ | テスト用に作った、架空の動画と名前 |
| WebKit | Safari のブラウザエンジン。Playwright は Mac・Linux 用の WebKit を動かす |
| 回帰 | 直したところや前から動いていたところが、別の変更で壊れること |
| マイグレーション | DB のテーブルや索引を作り変える SQL。`migrations/` に置き、`cmd/migrate` が流す |
| DDL・DML | DDL はテーブルや索引を作り変える SQL (`CREATE` など)。DML はデータを読み書きする SQL (`INSERT`・`UPDATE` など) |
| `CREATE INDEX ASYNC` | DSQL で索引を作る文。裏で作られるので、完了を待ってから使う。PostgreSQL では構文エラーになる |
| 競合エラー (40001) | 2 つの処理が同じ行を同時に書き換えたとき、後から確定しようとした側に DB が返すエラー。詳しくは[下](#conflict-error-40001) |
| services | GitHub Actions で、ジョブの横に一緒に起動するコンテナ。CI の PostgreSQL に使う |
| `workflow_dispatch` | GitHub Actions のワークフローを、画面から手で起動できるようにする設定 |
| TOTP | 30 秒ごとに変わる 6 桁の数字でのログイン (認証アプリのワンタイムパスワード) |
| 照合順序 C | 文字列を文字のコードの順に並べる設定。DSQL はこれだけに対応する |
| ビルドタグ | Go のファイルを、指定したときだけビルドに含める仕組み (`//go:build`) |

### Conflict error (40001)

40001 は、DB が「ほかの処理と同じ行を同時に書き換えたので、この書き込みは取り消した。やり直してほしい」と返すときのエラーの番号。PostgreSQL が決めた番号 (`serialization_failure`) で、DSQL も同じ番号を返す。

```mermaid
sequenceDiagram
  participant A as Aさん (削除)
  participant DB as DSQL
  participant B as Bさん (削除)
  A->>DB: 動画 1 を書き換える
  B->>DB: 動画 1 を書き換える
  A->>DB: 確定 (COMMIT)
  DB-->>A: 成功
  B->>DB: 確定 (COMMIT)
  DB-->>B: 40001 (A さんと重なったので取り消し)
  B->>DB: アプリが最初からやり直す
  DB-->>B: 最新の状態 (A さんが削除済み)
```

- **起きる理由:** DSQL は書き換えの途中でロックを取らない。確定するときに、ほかの処理と同じ行を書き換えていないかを調べ、重なっていれば後の側を取り消す
- **起きる頻度:** 家族がまったく同時に同じ動画を操作したときだけなので、まれ
- **アプリの対応:** 受け取ったら、COMMIT を含むトランザクション全体を決まった回数だけやり直す。利用者にはエラーを見せない ([Backend](backend.md))
- **PostgreSQL との違い:** DSQL は確定 (COMMIT) のときに返す。PostgreSQL は、同じ行への 2 つ目の書き換え (UPDATE) のときに返す。テストの場所が単体と結合に分かれるのはこのため ([Local PostgreSQL](#local-postgresql))

## Types

| 種類 | 何を確かめるか | 使うもの | どこで | いつ |
|---|---|---|---|---|
| 単体 | 部品ごとの動き ([下の一覧](#unit)) | なし (DB・S3・Cognito はフェイク) | 手元・CI | `app/` を変えた PR ごと |
| 結合 | DB を通した動き ([下の一覧](#integration)) | PostgreSQL 16 のコンテナ (S3・Cognito はフェイク) | 手元・CI (services の postgres) | `app/` を変えた PR ごと |
| VRT | 主な画面の見た目 (Chrome・iPhone の画面幅) | 手元の構成 (Go のサーバー・PostgreSQL・フェイク・合成のテストデータ) | CI・Chromatic | 画面に関わる PR ごと |
| スモーク | dev の CloudFront の URL で、`/` が `Hello` を返すか。ログインを作ったら、`/auth/login` が Cognito への 302 を返すかに変える | `dev` | `deploy.yml` | main にマージするたび |
| E2E | 主な操作を画面から通しで行う (一覧・再生・お気に入り・削除と復元・小さな動画のアップロード) | `dev` | `deploy.yml` (macOS のランナー)・手元 | main にマージするたび |
| 実機 | 自動化できない操作 ([下の一覧](#device)) | iPhone | 手元 | リリースの前。画面の見た目は、画面を変えたときにも |

PR からリリースまでの流れ:

```mermaid
flowchart TD
  PR["PR"] --> UI["単体・結合 (app/ を変えたとき)"]
  PR --> V["VRT (画面を変えたとき)"]
  UI --> M["main にマージ"]
  V --> M
  M --> DD["dev にデプロイ"]
  DD --> DS["スモーク (dev)"]
  DS --> E["E2E (dev)・主な画面のスクリーンショットを残す"]
  E -->|"落ちたら"| N["Actions の失敗として知らせる"]
  E --> R["スクリーンショットと実機 (iPhone) の確認"]
  R --> T["タグ v* を打つ"]
  T --> A["Actions の画面で承認"]
  A --> PD["prod にデプロイ"]
```

※ VRT の差分が承認待ちでも、マージは止めない
※ E2E が落ちてもリリースは止めない。タグを打つかは結果を見て判断する
※ dev の CloudFront には地域制限がないので、GitHub のランナーからスモークと E2E が届く ([ADR-0030](../adr/0030-dev-no-geo-restriction.md))。prod は `JP` だけを許可するので、ランナーからは試さない

## Unit

- 集約の不変条件。状態の遷移は、状態の組み合わせを表にして表駆動テストですべて試す (`domain`)
- 状態を変える操作 (投稿・削除・復元など)。リポジトリはフェイクに差し替える (`usecase/command`)
- HTTP の応答 (ステータス・ヘッダー・HTML)。`httptest` で確かめる (`adapter/web`)
- API Gateway から届くイベントと net/http の変換 (`adapter/apigw`)
- JWT の検証・署名付き URL・middleware・テンプレート
- マイグレーションのファイルが DSQL の制約を守っているか。`migrations/` を走査して確かめる ([Backend](backend.md))
- COMMIT のときに競合エラー (40001) が返ったら、トランザクション全体をやり直すか。フェイクにわざとエラーを返させて確かめる
- 契約テストを、フェイクに流す

## Integration

- 契約テストを、本物の store (PostgreSQL) に流す
- 画面用の読み取り (`usecase/query`) の SQL
- 同じ行への 2 つ目の UPDATE で競合エラー (40001) が出ても、やり直したあとに正しい状態になるか
- リクエストを受けてから DB に書くまでの通し (主な操作だけ)

フェイクと本物の DB に、同じテストを流す:

```mermaid
flowchart LR
  T["契約テスト (1 組)"] --> F["フェイク (単体)"]
  T --> R["PostgreSQL のコンテナ (結合)"]
  F --> OK["両方で通れば、フェイクは本物と同じように振る舞う"]
  R --> OK
```

※ フェイクだけが通り、本物で落ちたら、フェイクが本物とずれている。フェイクを直す
※ 契約テストは、インターフェースを持つパッケージに公開の関数で置く ([Backend](backend.md))

## Local PostgreSQL

DSQL の公式のエミュレーターはないので、結合テストと手元の開発はローカルの PostgreSQL 16 に接続する。DSQL との違いは、次のように補う。

| DSQL との違い | 補い方 |
|---|---|
| DSQL は分離レベルが REPEATABLE READ に固定 | PostgreSQL では pgx の `TxOptions` で明示して合わせる |
| DSQL は照合順序が C だけ | PostgreSQL のデータベースも照合順序 C で作る。既定のままだと、文字列の並び順が DSQL と変わる |
| 競合エラー (40001) は、DSQL では COMMIT のとき、PostgreSQL では 2 つ目の UPDATE のときに出る | COMMIT のときの再試行は単体で、UPDATE のときの再試行は結合で確かめる |
| `CREATE INDEX ASYNC` は PostgreSQL では通らない | `cmd/migrate` が PostgreSQL のときだけ `INDEX` に置き換える ([Backend](backend.md)) |
| DDL と DML を 1 つのトランザクションに混ぜられない | 単体でマイグレーションのファイルを検査し、`deploy.yml` で `dev` に流す |
| 1 トランザクションで書き換えられるのは 3,000 行まで | 一度に書き換える行数を、設計で上限より小さく抑える |

結合テストで UPDATE のときの 40001 を決まって起こす手順は次のとおり。PostgreSQL は、トランザクションの最初の文でスナップショットを取るので、先に SELECT が要る。

1. tx2 で SELECT する
2. tx1 が UPDATE して COMMIT する
3. tx2 が UPDATE する

## VRT

```mermaid
flowchart LR
  subgraph ci["CI"]
    S["手元の構成 (Go のサーバー・PostgreSQL・フェイク・合成のテストデータ)"] --> P["Playwright の Chromium で画面を開き、HTML・CSS・画像を記録する"]
  end
  P --> CH["Chromatic が Chrome で描画し、スクリーンショットを撮る"]
  CH --> C{"基準画像と同じか"}
  C -->|"同じ"| OK["通る"]
  C -->|"違う"| W["承認待ちになる (マージは止めない)"]
  W -->|"意図した変更"| U["Chromatic の画面で承認し、新しい基準画像にする"]
  W -->|"崩れ"| F["HTML・CSS を直す"]
```

- Chromatic の無料枠 (月 5,000 枚・Chrome だけ) で使う。使い切ると、次の月まで止まる ([無料枠の上限](https://www.chromatic.com/docs/faq/free-plan-snapshot-limit/))
- 基準画像は Chromatic に置き、git には入れない
- マージの必須チェックにはしない (`ci-ok` にも含めない)。誤検知でマージが止まらないようにするため
- 画面の内容が外部 (Chromatic) に送られるので、合成のテストデータだけを使う。`dev` のデータや、家族の動画・名前は入れない
- Cognito と S3 は、フェイク (`usecasetest`) に差し替える。フェイクのログインはビルドタグを付けたときだけバイナリに入れる。本番で有効になると、ログインを素通りできてしまうため ([Backend](backend.md))
- 動画の部分と日時などの変わる部分は、`data-chromatic="ignore"` などで比較から外す ([要素を比較から外す](https://www.chromatic.com/docs/ignoring-elements/))
- 比べるのは、一覧・詳細・削除した動画・アップロードなどの主な画面 (iPhone の画面幅)。部品の見本ページ (`/_catalog`。#28 で方針を決める) ができたら、それも撮る
- 確かめるのは「前と見た目が変わっていないか」だけ。Safari だけで起きる崩れは見つからないので、[実機](#device)と [E2E のスクリーンショット](#e2e)で見る
- 最初の画面を作るときに 1 画面で試し、htmx の画面を正しく撮れるかと、squash マージのあとも基準画像が引き継がれるかを確かめる

## E2E

- Playwright の WebKit で `dev` を操作する。`deploy.yml` が `dev` へのデプロイの後に流し、落ちたら Actions の失敗として知らせる。リリースは止めない
- macOS のランナーで動かす。動画のコーデックが Linux の WebKit と大きく違い、再生を試せないため。public リポジトリなので、macOS のランナーも無料
- 主な画面のスクリーンショットを撮り、1 つの HTML にまとめて Actions の成果物として残す。比較はせず、画面を変えたときとタグを打つ前に人が見て、Safari だけの崩れに気づくために使う。public リポジトリの成果物は、GitHub にログインした人なら誰でも見られるので、`dev` には架空の動画と名前だけを置く
- マージが続いても E2E が同時に走らないよう、`deploy.yml` に `concurrency` を付ける。`cancel-in-progress` は `false` にする。前のデプロイを途中で取り消すと、マイグレーションの途中で止まるおそれがあるため
- `prod` には流さない。テストで上げた動画が家族の一覧に出るため
- 流し直すときは、`e2e.yml` (workflow_dispatch) か手元から実行する。Dependabot の自動マージでは `deploy.yml` が起動しないので、必要なら手で流す
- テストで上げた動画は、テストの最初と最後に完全削除する。途中で落ちて残った前回の動画も、次の回の最初に消える
- ログインは `dev` にだけ作ったテスト用の家族で、予備のパスワードと TOTP を使う (秘密は GitHub のシークレット)
- テストは `e2e/` に置く。依存は `@playwright/test` と、VRT の `chromatic`・`@chromatic-com/playwright` だけ ([ADR-0031](../adr/0031-playwright.md))

## Device

Playwright の WebKit は iPhone の Safari とは別物で、iOS の画面も操作できない。次はリリースの前に iPhone で確かめる。

- パスキーでのログイン
- ホーム画面からの起動
- 複数の動画のアップロードと、アプリを離れて中断したあとの再開
- 再生と、選んだ動画の保存

画面を変えたときは、main にマージしたあとに iPhone で `dev` を開き、変えた画面の見た目も確かめる。Safari だけの崩れは新しい CSS を書いたときに起きやすく、前との比較 (VRT) では見つからないため。

iPhone の Chrome も中身は WebKit なので、ブラウザを絞っても自動化は進まない。iOS シミュレーターと Appium (XCUITest) で自動化できるかは [#40](https://github.com/Inouey1008/family-video/issues/40) で試す。

## Regression

- 回帰のための別の仕組みは持たない。上のテストを毎回流すことが回帰の確認になる
- 不具合を直すときは、再現するテストを、いちばん低い層に先に足す

## CI

`ci.yml` の `go` ジョブで、次を流す。VRT は画面を作るときに足す。

- `gofmt -l`
- `go vet`
- `go test -race ./...` (結合テストの PostgreSQL は、DB を作るときにジョブの services で起動する)
- `govulncheck`

## Dependabot

`app/` (gomod) は Dependabot の対象にしている。`e2e/` (npm) は、作るときに足す。`e2e/` の更新は、E2E が PR では流れないので、自動マージの対象から外す。
