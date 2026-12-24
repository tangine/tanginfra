# tanginfra

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tanginfra/releases)

TANGDOWN 업무에서 Google 계정 정보를 확인하고 메일을 보내거나 작업을 큐에 넣는 Go 라이브러리다.

## 설치와 확인

Go 1.27.5 기준이다. [go.mod](go/go.mod)의 상대 경로를 유지하도록 같은 상위 폴더에서 다음 명령을 실행한다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangstd.git
git clone https://github.com/tangine/tanginfra.git
cd tanginfra/go
GOWORK=off go test ./pkg/config ./pkg/mail -run '^Test(GetEnv|LoadSMTPConfig)$'
```

Go에서 가져올 때는 `github.com/tangine/tanginfra/go/pkg/config`처럼 패키지까지 지정한다. 다른 프로젝트에서 로컬 판본을 사용할 때는 호스트의 Go 워크스페이스에 각 저장소의 `go` 디렉터리를 등록한다. 예제 문서의 `tangstd/…`는 TANGDOWN 참조 이름이다.

## 패키지

- [google](go/pkg/google/README.md)은 Google tokeninfo 조회와 클레임 검사를 분리한다. [계정 확인 예제](tangdown/infrademo/Identity.tangdown.md)는 호스트가 설정한 `GOOGLE_CLIENT_ID`로 검증한 후 `sub`를 계정 식별자로 사용한다.
- [mail](go/pkg/mail/README.md)은 SMTP 설정과 메일 전송을 담당한다. [비밀번호 재설정 예제](tangdown/infrademo/Reset.tangdown.md)는 호스트가 수신 주소와 토큰을 준비하고 [tangweb](https://github.com/tangine/tangweb)이 응답을 구성한다. 접수 응답만으로 실제 배달을 확인할 수 없다.
- [queue](go/pkg/queue/README.md)는 작업 발행과 구독을 제공한다. 메모리 백엔드는 프로세스가 종료되면 대기 중인 작업을 잃는다.
- [config](go/pkg/config/README.md)는 Go 초기화 코드에서만 호출한다. `Get`은 미설정 시 빈 문자열을 반환하며 `MustGet`은 값이 비면 패닉을 일으킨다.

## 사용 예

호스트가 발급한 토큰을 확인하는 업무의 일부다. 첫 호출에는 Google 서버로 나가는 네트워크 연결이 필요하다. 위 테스트에서는 실제 토큰과 SMTP 계정을 사용하지 않는다.

```markdown
1. {id-token: 맥락["token"]} 로 `google`.`FetchTokeninfo` 해서 {tokeninfo: 맥락["info"]} 에 쓴다
2. {tokeninfo: 맥락["info"], client-id-env: "GOOGLE_CLIENT_ID"} 로 `google`.`ValidateClaims` 해서 {google: 맥락["google"]} 에 쓴다
```

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 주도하고, [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했다.

## 라이선스

[MIT](LICENSE)로 배포한다. 출처와 의존성 고지는 [NOTICE](NOTICE)에 정리했다.
