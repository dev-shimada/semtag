# semtag

Git の semver タグを対話的に作成・管理する CLI ツール。

## Features

- 現在の最新タグから次のバージョン候補（patch / minor / major）を提示
- プレリリース対応（alpha, beta, rc）
- タグの削除・リモートへの push
- bubbletea ベースの TUI

## Install

### Homebrew

```sh
brew tap dev-shimada/semtag
brew install semtag
```

### Go

```sh
go install github.com/dev-shimada/semtag@latest
```

## Usage

### バージョンタグの作成

```sh
semtag
```

最新の git タグを検出し、次のバージョン候補を表示します。矢印キーで選択して Enter で確定するとタグが作成されます。

**安定版が最新の場合:**

```
Current: v1.2.3
▸ patch      v1.2.4
  minor      v1.3.0
  major      v2.0.0
  prepatch   v1.2.4-alpha.1
  preminor   v1.3.0-alpha.1
  premajor   v2.0.0-alpha.1
```

**プレリリースが最新の場合:**

```
Current: v2.0.0-alpha.3
▸ alpha      v2.0.0-alpha.4
  beta       v2.0.0-beta.1
  rc         v2.0.0-rc.1
  release    v2.0.0
```

### タグの削除

```sh
semtag -d
```

最新の semver タグをローカルから削除します。

### タグの push

```sh
semtag push
```

最新の semver タグを `origin` に push します。

## Requirements

- Go 1.26+
- Git
