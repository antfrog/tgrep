# tgrep

[English](README.md) · 한국어 · [日本語](README.jp.md)

`tgrep`으로 원문을 검색하고, 대응하는 번역을 앞뒤 문맥과 함께 확인할 수 있습니다.
[kubernetes docs](https://github.com/kubernetes/website)를 번역하면서, 해당 단어의 다른 페이지 번역문을 일괄로 찾기 위해서 만든 도구입니다.

[검색부터 번역 파일 열기까지 GIF로 보기](assets/tgrep-demo.gif)

## 설치

macOS와 Linux에서 Homebrew로 설치할 수 있습니다.

```sh
brew install antfrog/tap/tgrep
```

Homebrew가 Apple Silicon·Intel Mac 또는 Linux ARM64·x86_64에 맞는 바이너리를 내려받습니다.

### 소스에서 설치

저장소를 복제한 뒤 Go 1.23 이상과 C 컴파일러로 빌드해 설치합니다.

```sh
GOBIN="$HOME/.local/bin" go install ./cmd/tgrep
```

저장소의 `./tgrep`을 직접 실행할 수도 있습니다. 이 명령은 `bin/tgrep`을 빌드한 뒤 현재 작업 디렉터리에서 실행합니다. 테스트는 `go test ./...`로 실행합니다.

## 검색하기

언어별 디렉터리에 같은 경로의 문서를 둡니다. 예를 들어 영어 원문이 `en/guide/setup.md`라면 한국어 번역은 `ko/guide/setup.md`, 일본어 번역은 `ja/guide/setup.md`에 둡니다.

```sh
cd docs
tgrep 'sign in'
```

`↑`·`↓`로 결과를 고르면 위쪽에 원문과 번역이 표시됩니다. 영어 원문을 검색하면 일본어 미리보기에서 비교 화면과 같은 줄이 강조됩니다. 결과가 많으면 `setup`처럼 경로 일부나 원문의 줄 번호를 입력해 목록을 좁힙니다. `Esc`로 검색을 종료합니다.

검색어 없이 `tgrep`만 실행하면 이전 검색어 중에서 고르거나 새 검색어를 입력할 수 있는 검색(히스토리) 화면이 먼저 열립니다. `Enter`로 선택한 검색어(일치하는 항목이 없으면 입력한 검색어)를 검색하고, `Tab`으로 선택한 검색어를 입력창에 불러와 수정할 수 있으며, `Alt-Enter`로 입력한 검색어를 바로 검색합니다. 검색어 없이 실행했을 때는 검색 결과에서 `Esc`를 누르면 검색 화면으로 돌아가고, 거기서 `Esc`를 누르면 종료합니다. 검색어와 함께 실행하면 검색 결과에서 `Esc`를 누를 때 바로 종료합니다.

![setup으로 결과를 좁히고 guide/setup.md의 6번째 줄을 영어·한국어·일본어로 미리 보는 화면](assets/tgrep-search.png)

검색어는 대소문자를 구분하지 않는 확장 정규식입니다. 번역이 하나 이상 있는 원문만 검색하며, 숨김 경로와 Git 제외 규칙에 해당하는 미추적 파일은 건너뜁니다.

백틱 3개 이상으로 여는 코드 블록은 검색 결과에서 제외합니다. 블록 뒤의 본문은 원래 줄 번호로 표시됩니다.

## 비교하기

검색 결과에서 **`F1`**을 누르면 왼쪽에 원문, 오른쪽에 첫 번째 번역이 열립니다. **`F2`**는 두 번째 번역을 엽니다. 예를 들어 `TGREP_TARGET_LANGS=ko,ja`이면 `F1`은 한국어, `F2`는 일본어입니다. 이 단축키는 `PATH`에 있는 Vim의 `WinScrolled` 이벤트를 사용합니다. Vim 9에서 지원합니다.

비교 화면을 열면 원문과 번역에서 처음 입력한 검색 패턴에 일치하는 부분이 강조됩니다.

![Vim에서 영어 원문과 한국어 번역의 6번째 줄을 좌우로 비교하는 화면](assets/tgrep-compare.png)

- 처음에는 두 패널이 함께 스크롤됩니다. 긴 줄은 패널 너비에 맞춰 줄바꿈되며, `↑`·`↓`로 한 줄씩, `Page Up`·`Page Down`으로 한 페이지씩 이동합니다.
- 따로 읽으려면 `s`를 누르고 `←`(`Ctrl-h`)로 원문, `→`(`Ctrl-l`)로 번역을 선택해 스크롤합니다. `s`를 다시 누르면 선택한 패널의 위치에서 연동을 재개합니다.
- `Esc`를 누르면 같은 검색 결과로 돌아옵니다.

영어 원문과 일본어 번역을 비교할 때는 검색 결과 앞에서 가장 가까운 공통 앵커나 대응하는 마크다운 제목을 찾아 문단 순서와 문단 안의 줄 번호를 맞춥니다. 기준이 될 앵커나 제목이 없으면 문서 처음부터 셉니다. 원문에서 찾은 줄이 일본어 문단의 길이를 넘으면 그 문단의 마지막 줄을 표시합니다. 연동 스크롤은 처음 맞춘 두 줄의 간격을 유지합니다.

## 바로 편집하기

검색 결과에서 **`Enter`**를 누르면 `TGREP_TARGET_LANGS` 순서에서 처음 찾은 번역 파일이 `$EDITOR`(기본값 `vi`)로 열립니다. 아래는 영어 원문에서 찾은 6번째 줄의 한국어 번역을 Vim에서 수정하는 모습입니다.

![Vim 입력 모드에서 ko/guide/setup.md의 6번째 줄을 ‘워크스페이스에 로그인합니다.’로 수정한 화면](assets/tgrep-edit.png)

vi, Vim, Neovim, nano, Emacs, VS Code에서는 선택한 줄로 바로 이동합니다. 그 외 편집기에는 파일 경로만 전달합니다.

## 설정

`~/.config/tgrep/config`에 기본값을 지정할 수 있습니다. zsh가 있으면 zsh로, 없으면 `/bin/sh`로 파일을 읽습니다. 아래 예시는 두 셸에서 모두 동작합니다.

```sh
TGREP_DOCS_DIR="$HOME/kubernetes/website/content"
TGREP_ORIGIN_LANG=en
TGREP_TARGET_LANGS=ko,ja
TGREP_ENTER_ACTION=edit
```

검색 전에 원문 디렉터리와 설정에 지정한 모든 번역 디렉터리를 확인합니다. 디렉터리가 없으면 해당 경로를 표시하고 종료합니다. 영어 원문과 한국어 번역만 있다면 설정 파일에 `TGREP_TARGET_LANGS=ko`를 지정하세요.

| 설정 | 기본값 | 설명 |
| --- | --- | --- |
| `TGREP_DOCS_DIR` | `.` | 언어별 디렉터리를 담고 있는 상위 디렉터리입니다. 상대 경로는 현재 작업 디렉터리를 기준으로 합니다. |
| `DOCS_{LANGCODE}_ROOT` | `TGREP_DOCS_DIR/<lang>` | 원문 또는 번역의 언어별 디렉터리입니다. 상대 경로는 `TGREP_DOCS_DIR` 기준입니다. `pt-BR`에는 `DOCS_PT_BR_ROOT`를 사용합니다. |
| `TGREP_ORIGIN_LANG` | `en` | 검색할 원문의 언어입니다. |
| `TGREP_TARGET_LANGS` | `ko,ja` | 미리 볼 번역 언어 목록입니다. 여러 개는 쉼표로 구분합니다. |
| `TGREP_ENTER_ACTION` | `edit` | Enter 키의 동작입니다. `edit`는 첫 번째 번역 파일을 `$EDITOR`(기본값 `vi`)로 엽니다. `print`는 원문 경로, 줄 번호, 일치한 내용을 출력합니다. |
| `TGREP_HISTORY_FILE` | `$XDG_STATE_HOME/tgrep/history` 또는 `~/.local/state/tgrep/history` | 최근 검색어를 저장하는 파일 경로입니다. |
| `TGREP_BEFORE_LINES` | `3` | 일치한 줄 앞에 표시할 줄 수(0 이상)입니다. |
| `TGREP_AFTER_LINES` | `3` | 일치한 줄 뒤에 표시할 줄 수(0 이상)입니다. |
| `TGREP_BEFORE_LINES_{LANGCODE}` | `TGREP_BEFORE_LINES` 값 | 언어별 앞 문맥입니다. `TGREP_BEFORE_LINES_PT_BR=1`이면 `pt-BR`에서 앞 1줄을 표시합니다. |
| `TGREP_AFTER_LINES_{LANGCODE}` | `TGREP_AFTER_LINES` 값 | 언어별 뒤 문맥입니다. `TGREP_AFTER_LINES_KO=5`이면 한국어 번역에서 뒤 5줄을 표시합니다. |

예를 들어 한국어 번역이 별도 저장소에 있다면 `DOCS_KO_ROOT="$HOME/website-ko/content"`로 설정합니다. 그러면 영어 원문 `en/guide/setup.md`에 대응하는 한국어 번역을 `$HOME/website-ko/content/guide/setup.md`에서 찾습니다.

환경변수에 비어 있지 않은 값이 있으면 해당 실행에서는 설정 파일보다 그 값이 우선합니다. 예를 들어 상위 디렉터리와 원문 언어는 설정 파일에서 읽고 일본어 번역만 보려면 다음과 같이 실행합니다.

```sh
TGREP_TARGET_LANGS=ja tgrep 'sign in'
```

## 라이선스

[MIT 라이선스](LICENSE)
