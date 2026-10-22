#!/bin/bash
set -e

go version
export GO111MODULE=on
if [ -z "${Go_Proxy}" ]; then
  echo "WARNING: Go_Proxy parameter is not set, keep current GOPROXY"
else
  export GOPROXY="${Go_Proxy}"
fi
export GONOSUMDB=*
export GOSUMDB=off

# Install coverage tools
go mod tidy
# gocov版本与go版本密切相关,建议先社区查询版本兼容性https://pkg.go.dev/github.com
go install github.com/axw/gocov/gocov@v1.1.0
go install github.com/AlekSi/gocov-xml@v1.1.0
go install github.com/matm/gocov-html/cmd/gocov-html@v1.4.0
go install github.com/jstemmer/go-junit-report@v1.0.0

mkdir -p Coverage-Report

# Run tests
GO_TEST_ARGS=(-tags debug ./... -v -failfast=false -coverprofile=Coverage-Report/dbops.out -cover)
if ! go test "${GO_TEST_ARGS[@]}" > Coverage-Report/test-output.txt 2>&1; then
  echo "===== go test FAILED, failed test cases: ====="
  grep -E "^--- FAIL:" Coverage-Report/test-output.txt | sed "s/^--- FAIL: //" | sort -u
  echo "WARNING: go test has failures, still generate report and continue"
fi

# Generate JUnit XML report
cat Coverage-Report/test-output.txt | go-junit-report > Coverage-Report/report.xml

# Full coverage report (XML)
gocov convert Coverage-Report/dbops.out | gocov-xml > Coverage-Report/coverage.xml

# Full coverage report (HTML)
gocov convert Coverage-Report/dbops.out | gocov-html > Coverage-Report/index.html

cat Coverage-Report/test-output.txt