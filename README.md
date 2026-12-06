# 231 계산기 V1.2
Made by Lee Sang IL

Windows 10/11 64비트 (x64), 무설치 수식 계산기.

## V1.2 변경 사항
- V1.1 RTF 초기화 방식 제거, 문자별 직접 서식 지정
- 원식과 단계별 풀이에 동일한 단계 색상 적용
- 작은 글씨와 단계당 한 줄로 표시, 긴 수식은 스크롤 가능
- RichEdit 사용 불가 시 일반 텍스트 표시로 대체
- 계산기 아이콘 내장 (16/24/32/48/64/128/256 px)

## 사용 방법
수식 입력 후 Enter 또는 계산 버튼.
예: `12 + 3.4 * 5 / 6 + (7+8)` = 29.8333333333333
- 결과 복사 / 과정 복사 / 초기화 / 종료
- DEG: 도 단위, 해제: 라디안. Ctrl+A 전체 선택, Esc 초기화.
- 사칙연산, 괄호, 삼각함수, 로그, 제곱, 제곱근, 백분율, 팩토리얼, Pi, e, Ans.

## 빌드
Go 1.23+, Python Pillow, clang 필요.
```sh
python -m pip install Pillow
python make_icon.py
clang --target=x86_64-w64-windows-gnu -x assembler -c icon_resource.s.txt -o icon_windows_amd64.syso
go test -v
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-H windowsgui -s -w" -o 231-Calculator.exe .
```
Windows PowerShell에서는 환경 변수 설정에 `$env:GOOS="windows"` 등의 문법을 사용하세요.
계산 및 색상 매핑 단위 테스트와 로컬 Windows x64 교차 빌드를 완료했습니다. Windows 실환경 GUI 실행은 미검증입니다.

## 다운로드
[Releases](https://github.com/lsj2310-boop/231-Calculator/releases)
