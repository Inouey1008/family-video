# ADR-0031: E2E と VRT に Playwright (Node・yarn) を使う

- Status: Accepted
- Date: 2027-01-02

## Context

- 画面の見た目の崩れと、一覧・再生・アップロードなどの操作を、自動で確かめたい
- サポートは iPhone の Safari だけ ([ADR-0003](0003-support-safari.md))。Playwright の WebKit は Safari のエンジンで、画面幅も指定できる
- [ADR-0004](0004-mpa.md) で npm を使わないと決めたのは、配る画面のビルドについて。テストの道具は本番に入らないので、別に扱う
- VRT (`toHaveScreenshot`) の基準画像は OS とブラウザごとに別になる。公式の Docker イメージの中で作れば、環境の差を抑えられる
- Linux の WebKit は動画のコーデックが違い、再生を試せない

## Decision

- E2E と VRT に Playwright を使う。Node と yarn で入れ、`e2e/` に置く。
- VRT は、手元の構成 (Go のサーバー・PostgreSQL・フェイク・合成のテストデータ) に対して、公式の Docker イメージの中で PR ごとに流す。
- E2E は main へのマージのたびに、`dev` へのデプロイの後に macOS のランナーで流す。落ちてもリリースは止めない。
- 詳細は [Testing](../specs/testing.md) を参照。

## Alternatives

| 案 | 選ばなかった理由 |
|---|---|
| playwright-go | 非公式で、公式の Docker イメージや `toHaveScreenshot` の最新の機能に追従する保証がない |
| VRT を入れない | 画面は少ないが、CSS や HTML の変更で崩れても気づけない |
| E2E を手動だけにする | 流し忘れると、壊れたままタグを打ってしまう |
| E2E を Linux のランナーで流す | 動画の再生を試せない |

## Consequences

- Node と yarn の依存が増える。本番のコードには入らず、ビルドにも使わない。Dependabot で更新を追う。
- VRT のため、Cognito と S3 のフェイクで手元の構成を動かせるようにする。フェイクのログインは本番で有効にならないようにする。
- E2E を GitHub のランナーから `dev` に流すため、`dev` の CloudFront には地域制限をかけない ([ADR-0030](0030-dev-no-geo-restriction.md))。
- Playwright の WebKit は iPhone の Safari とは別物なので、実機の確認は残る。

## References

- [Playwright: Visual comparisons](https://playwright.dev/docs/test-snapshots)
- [Playwright: Docker](https://playwright.dev/docs/docker)
- [Playwright: Browsers](https://playwright.dev/docs/browsers)
