# postgresql-advisory-lock-sample

PostgreSQL の advisory lock を使って、同じ処理が呼び出し元によって `待つ / 即諦める` を使い分けるサンプルです。

## 動かし方

PostgreSQL を起動：

```bash
docker compose up -d
```

デモを実行：

```bash
go run ./cmd/demo
```

## デモシナリオ

3つの goroutine が同じ key (`demo:job`) を取りに行きます。

- `AdvisoryLock` (blocking版) でロック取得 → 5秒保持 → 解放
- `TryAdvisoryLock` (try版) で取得を試みる → A が保持中なので即諦める
- `AdvisoryLock` (blocking版) で取得を試みる → A が解放するまで待ち続ける

期待される出力例:

```
[A] AdvisoryLock を呼ぶ...
[A] ロック取得 ✅
[B] TryAdvisoryLock を呼ぶ...
[B] 取れなかったのでスキップ ❌
[C] AdvisoryLock を呼ぶ (待つ)...
... (5秒経過) ...
[A] 解放
[C] ロック取得 ✅ (A の解放を待った)
done
```

`try` 版は即諦める、`blocking` 版は待つ、という挙動の対比がログから見て取れます。

## ファイル構成

- `postgres/advisory_lock.go` - advisory lock の helper (`TryAdvisoryLock` / `AdvisoryLock`)
- `cmd/demo/main.go` - 並行に動かして挙動を見せるデモ
- `docker-compose.yml` - PostgreSQL 16
