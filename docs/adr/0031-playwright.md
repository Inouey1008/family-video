# ADR-0031: E2E は Playwright、VRT は Chromatic で行う

- Status: Accepted
- Date: 2027-01-02

## Context

- 画面の見た目の崩れと、一覧・再生・アップロードなどの操作を、自動で確かめたい
- サポートは iPhone の Safari だけ ([ADR-0003](0003-support-safari.md))。Playwright の WebKit は Safari のエンジンで、画面幅も指定できる
- [ADR-0004](0004-mpa.md) で npm を使わないと決めたのは、配る画面のビルドについて。テストの道具は本番に入らないので、別に扱う
- VRT は、崩れていないのに差分が出る誤検知が起きやすい。そのたびにテストが落ち、基準画像を撮り直して commit するのは手間がかかる。差分を画面で見て承認できる形にしたい
- 固定費はほぼ 0 円にする (PRD の Cost)
- Linux の WebKit は動画のコーデックが違い、再生を試せない

## Decision

- E2E に Playwright の WebKit を使う。Node と yarn で入れ、`e2e/` に置く。
- E2E は main へのマージのたびに、`dev` へのデプロイの後に macOS のランナーで流す。落ちてもリリースは止めない。主な画面のスクリーンショットを残す。
- VRT は Chromatic の無料枠を使い、Chrome で比べる。手元の構成 (Go のサーバー・PostgreSQL・フェイク・合成のテストデータ) の画面を、PR ごとに送る。
- VRT の差分は Chromatic の画面で承認する。マージの必須チェックにはしない。
- Safari だけで起きる崩れは VRT で扱わず、実機と E2E のスクリーンショットで見る。
- 詳細は [Testing](../specs/testing.md) を参照。

## Alternatives

| 案 | 選ばなかった理由 |
|---|---|
| VRT を Playwright だけで行う (`toHaveScreenshot`) | 差分を承認する画面がなく、意図した変更のたびに基準画像を撮り直して commit する。撮影する環境も自分でそろえる必要がある |
| VRT を Argos と WebKit で行う | 無料枠で WebKit を使える見込みがある。ただし、VRT は前との比較なので、最初から Safari で崩れている画面は見つからず、WebKit で撮る効果は小さい |
| Chromatic の有料プランで Safari も比べる | 月額の固定費がかかる |
| VRT を入れない | 画面は少ないが、CSS や HTML の変更で崩れても気づけない |
| E2E に playwright-go を使う | 非公式で、Playwright の最新の機能に追従する保証がない |
| E2E を手動だけにする | 流し忘れると、壊れたままタグを打ってしまう |
| E2E を Linux のランナーで流す | 動画の再生を試せない |

## Consequences

- Node と yarn の依存が増える。本番のコードには入らず、ビルドにも使わない。Dependabot で更新を追う。
- 画面の内容が Chromatic に送られる。合成のテストデータだけを使い、家族の動画や名前は入れない。
- Chromatic の無料枠 (月 5,000 枚) を使い切ると、次の月まで VRT が止まる。条件が変わったら見直す。
- VRT のため、Cognito と S3 のフェイクで手元の構成を動かせるようにする。フェイクのログインは本番で有効にならないようにする。
- E2E を GitHub のランナーから `dev` に流すため、`dev` の CloudFront には地域制限をかけない ([ADR-0030](0030-dev-no-geo-restriction.md))。
- Playwright の WebKit は iPhone の Safari とは別物なので、実機の確認は残る。

## References

- [Playwright: Browsers](https://playwright.dev/docs/browsers)
- [Chromatic: Playwright](https://www.chromatic.com/docs/playwright/)
- [Chromatic: Pricing](https://www.chromatic.com/pricing)
- [Chromatic: Mandatory PR checks](https://www.chromatic.com/docs/mandatory-pr-checks/)
- [Argos: Playwright](https://argos-ci.com/integrations/playwright)
