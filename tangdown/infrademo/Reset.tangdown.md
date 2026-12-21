# 비밀번호 재설정 요청 접수

호스트가 발급한 토큰과 조회한 수신 주소를 받는다. 미등록 주소는 recipient에 빈 문자열을 준다. 요청 접수 여부만 반환하고 계정 유무와 SMTP 전송 결과는 공개하지 않는다.

## tangdown:주제
- 이 문서는 `infrademo` 의 `Reset` 이다

## tangdown:참조
- `mail` 은 `tangstd/mail` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다

## tangdown:업무
- `RequestReset` 을 한다면
  1. {to: 맥락["recipient"], token: 맥락["token"], subject: "비밀번호 재설정", body: "{{.link}}", link-path: "/reset", purpose: "reset", default-from: "support@example.org", default-base-url: "https://example.org"} 로 `mail`.`SendAccountMail` 해서 {accepted: 맥락["accepted"]} 에 쓴다
  2. {accepted: 맥락["accepted"]} 로 `response`.`JSON` 한다
