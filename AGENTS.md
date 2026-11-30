# tgrep 작업 지침

tgrep은 원문을 검색하고 대응하는 번역을 앞뒤 문맥과 함께 보여 주는 Go CLI다. 사용자에게 보이는 동작과 설정의 기준은 [README.md](README.md)다.

## 워크트리와 PR

로컬 환경에 RTK 사용 지침이 있으면 아래 셸 명령에도 `rtk` 접두어를 적용한다.

1. 이슈 본문과 댓글을 읽고 작업 범위를 확인한다. 기본 체크아웃에서 `git fetch origin main`을 실행한 뒤, `git worktree add -b <branch> .worktrees/<task> origin/main`으로 작업별 브랜치와 워크트리를 만든다. 같은 작업을 이어갈 때는 기존 워크트리를 사용한다.
2. 변경과 검증은 해당 워크트리에서 진행한다. 브랜치를 push하고 `main`을 대상으로 PR을 연다. PR에는 사용자에게 달라지는 점, 검증 결과, 관련 이슈를 적는다. 이슈를 완료하는 PR에는 `Closes #<번호>`를 쓴다.
3. CI 결과를 확인하고 PR 링크를 공유한다. 변경은 PR을 통해 병합한다. 병합 후 기본 체크아웃의 `main`은 `git pull --ff-only`로 동기화한다.
4. 워크트리를 정리할 때는 PR 병합 여부와 `git status --short --ignored`를 확인한다. 로컬 변경이나 보존할 파일이 있으면 먼저 보존하고, 완료한 작업의 워크트리만 `git worktree remove`로 제거한다.

PR을 열거나 `main`에 커밋이 push되면 `CI`가 Linux에서 `go vet ./...`와 `go test -race ./...`를 실행한다. macOS도 함께 검사하려면 Actions의 `Test`를 수동 실행한다.

`Claude Review`는 PR을 처음 열 때 PR diff를 읽고 한국어 리뷰를 댓글로 남긴다. 저장소의 Actions secret `CLAUDE_CODE_OAUTH_TOKEN`에 `claude setup-token`으로 발급한 토큰을 등록한다. 이 워크플로는 기본 브랜치의 정의로 실행되므로 PR 작성자가 제출한 코드를 체크아웃하거나 실행하지 않는다.

## 구현과 검증

- CLI 진입점은 `cmd/tgrep`에 둔다. 설정, 문서 탐색, 검색, 결과 선택, 편집기 연동은 `internal/`의 해당 패키지에서 확장한다.
- 이슈에서 변경을 요청한 범위 밖의 CLI 동작을 유지한다. 검색을 수정할 때는 대소문자를 구분하지 않는 확장 정규식, Git 제외 규칙, 코드 블록 뒤의 원래 줄 번호를 확인한다. 설정이나 UI 변경 시에는 `TGREP_*` 환경변수의 우선순위, 미리보기와 비교, Enter로 번역을 열거나 검색 결과를 출력하는 동작을 확인한다.
- 의존성은 가능한 한 Go 모듈로 가져와 바이너리에 포함한다. 서브모듈이나 사용자가 별도로 설치할 명령이 필요하면 기존 모듈로 해결하기 어려운 이유를 PR에 설명한다.
- 기능 추가와 버그 수정에는 해당 동작을 검증하는 단위 테스트를 작성한다. 명령 호출이나 키 동작이 바뀌면 CLI 통합 테스트 또는 실제 터미널에서도 확인한다. Go 변경은 `gofmt`으로 정리하고 CI와 같은 `go vet ./...`, `go test -race ./...`를 실행한다. 로컬 바이너리는 `go build -o bin/tgrep ./cmd/tgrep`으로 빌드해 루트의 `./tgrep` 런처를 보존한다.

## 사용자 문서

사용법이나 설치 절차가 달라지면 `README.md`, `README.kr.md`, `README.jp.md`를 함께 갱신한다. 소개는 원문 검색과 번역 문맥 확인 등 사용자가 할 수 있는 일을 짧게 설명한다. 설치는 `brew install antfrog/tap/tgrep`을 먼저 안내한다. Go와 C 컴파일러는 소스 빌드 항목에, Vim 요건은 비교 기능 항목에 둔다. 설치 안내는 이 저장소의 README에서 관리한다.

## 릴리스와 Homebrew 배포

1. 릴리스 작업에서는 배포할 변경이 `main`에 병합되고 CI가 통과했는지 확인한다. 새 안정 버전 이름은 `vMAJOR.MINOR.PATCH` 형식을 사용한다. `git tag -a <tag> <commit> -m <tag>`로 배포할 커밋을 지정하고 `git push origin <tag>`로 해당 태그를 push한다.
2. 태그 push가 [릴리스 워크플로](.github/workflows/release.yml)를 실행한다. 워크플로가 성공하고 GitHub Release에 macOS·Linux 각각의 arm64·amd64 아카이브 4개와 `SHA256SUMS`가 공개됐는지 확인한다. 릴리스 워크플로를 바꾸는 PR에서는 기준 커밋으로 패키징을 검증한다.
3. [antfrog/homebrew-tap](https://github.com/antfrog/homebrew-tap)의 전용 `.worktrees/<task>`에서 `Formula/tgrep.rb`의 버전과 플랫폼별 SHA-256을 해당 릴리스에 맞춰 갱신한다. 아카이브 이름과 `SHA256SUMS` 항목을 대조한 뒤 tap에 별도 PR을 연다.
4. tap CI에서 네 플랫폼 모두 `brew install antfrog/tap/tgrep`과 `brew test antfrog/tap/tgrep`이 통과하는지 확인한다. tgrep의 설치 안내도 바뀌면 두 PR을 서로 연결하고, 새 설치 명령을 제공하는 tap PR을 먼저 병합한다.
