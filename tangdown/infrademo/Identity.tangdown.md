# 구글 계정 확인

검증에 성공한 google의 sub를 계정 식별자로 사용한다. display-name은 표시용이며 이름이 비어 있으면 이메일의 로컬 부분을 쓴다. 최대 100자다.

## tangdown:주제
- 이 문서는 `infrademo` 의 `Identity` 이다

## tangdown:참조
- `google` 은 `tangstd/google` 에서 참조한다

## tangdown:업무
- `VerifyIdentity` 을 한다면
  1. {id-token: 맥락["token"]} 로 `google`.`FetchTokeninfo` 해서 {tokeninfo: 맥락["info"]} 에 쓴다
  2. {tokeninfo: 맥락["info"], client-id-env: "GOOGLE_CLIENT_ID"} 로 `google`.`ValidateClaims` 해서 {google: 맥락["google"]} 에 쓴다
