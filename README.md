# 231 계산기 v1.0
Made by Lee Sang IL

Windows 10/11 64비트용 수식 계산기. 수식을 입력하고 Enter 키 또는 계산 버튼을 누르면 하단에 현재 수식의 연산별 중간 결과와 전체 수식의 변화가 표시됩니다. 새 수식을 계산하면 이전 계산 과정은 교체됩니다.

## 사용 방법
- 결과 복사 / 과정 복사 / 초기화 / 종료
- DEG 체크: 각도(도), 해제: 라디안(기본값)
- Esc: 초기화, Ctrl+A: 전체 선택
- 예: `12 + 3.4 * 5 / 6 + (7+8)` = 29.8333333333333
- 예: `(1200-240)/1200*100` = 80

지원 연산: + - * / ^ ** % ! ( )
%는 앞 숫자를 100으로 나눕니다. 상수: Pi, e, Ans.
함수: sin cos tan asin acos atan arcsin arccos arctan atan2 sqrt abs ln log log10 log2 exp floor ceil round pow mod min max.
log는 상용로그, ln은 자연로그. 곱셈 기호 *를 명시하세요. 배정밀도 부동소수점, 표시값 최대 유효숫자 15자리.

## 빌드
Go 1.23 이상, Windows x64:
```powershell
go test -v
go build -trimpath -ldflags="-H windowsgui -s -w" -o "231 계산기.exe" .
```
계산 엔진 테스트 및 Windows x64 교차 컴파일을 완료했습니다. Windows 실환경 GUI는 미검증입니다.

[Releases](https://github.com/lsj2310-boop/231-Calculator/releases)
