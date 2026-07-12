# semtag

Git の semver タグを対話的に作成・管理する CLI ツール。

## Features

- 現在の最新タグから次のバージョン候補（patch / minor / major）を提示
- プレリリース対応（alpha, beta, rc）
- バージョンが書かれたファイルの更新とコミット（`.semtag.yaml`）
- リポジトリのスキャンによる `.semtag.yaml` の自動生成（`semtag init`）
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

### 設定ファイルの自動生成

```sh
semtag init
```

git 管理下のファイルをスキャンし、バージョンが書かれていそうなファイル（`VERSION`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pubspec.yaml`, `Chart.yaml`, `build.gradle`, `version.rb`, `version.go`, `*.csproj`, `*.gemspec` など）を検出して `.semtag.yaml` を生成します。ファイル名が一致しても、内容に semver 形式のバージョンが含まれない場合は対象になりません。

既存の `.semtag.yaml` がある場合は上書きしません（`--force` で上書き）。生成後は内容を確認し、更新したくないファイルのエントリを削除してください。

### バージョンファイルの更新

リポジトリルートに `.semtag.yaml`（または `.semtag.yml`）を置くと、タグ作成時にバージョンが書かれたファイルを新しいバージョンに書き換え、変更をコミットしてからタグを作成します。

```yaml
files:
  - path: VERSION
  - path: package.json
    pattern: '"version": "{version}"'
```

- `path`: 更新するファイルのパス（リポジトリルートからの相対パス）
- `pattern`: バージョンの位置を示すパターン。`{version}` の部分が `v` プレフィックスなしのバージョン（例: `1.2.4`）に置き換わります。省略時はファイル内の semver 形式の文字列（`1.2.3` や `2.0.0-rc.1` など）をすべて置き換えます。

ファイルに変更があった場合は `chore: bump version to vX.Y.Z` というコミットが作成され、タグはそのコミットを指します。設定ファイルがない場合は従来どおりタグのみ作成します。

### タグの削除

```sh
semtag -d
```

最新の semver タグをローカルから削除します。

タグが semtag の作成したバージョン更新コミット（`chore: bump version to vX.Y.Z`）を指していて、それが HEAD の場合は、コミットも巻き戻してバージョンファイルを元に戻します（`git reset --keep`）。タグの後に別のコミットがある場合や、semtag 以外で作成したタグの場合は、タグのみ削除します。

### タグの push

```sh
semtag push
```

最新の semver タグを `origin` に push します。

## Requirements

- Go 1.26+
- Git
