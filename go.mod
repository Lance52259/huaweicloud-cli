module hwcloudcli

go 1.26.0

require (
	github.com/AlecAivazis/survey/v2 v2.3.7
	github.com/c-bata/go-prompt v0.2.6-h1
	github.com/clbanning/mxj/v2 v2.7.0
	github.com/emmansun/gmsm v0.41.1
	github.com/fatih/color v1.18.0
	github.com/jmespath/go-jmespath v0.4.1-0.20220621161143-b0104c826a24
	github.com/sirupsen/logrus v1.9.4
	github.com/stretchr/testify v1.11.1
	golang.org/x/crypto v0.50.0
	golang.org/x/sys v0.43.0
	golang.org/x/term v0.42.0
	huaweicloud.com/cce/cce-iam-authenticator v1.0.1
	huaweicloud.com/obs/obs-util v0.0.5-202505211140-202505211140
)

replace golang.org/x/sys => golang.org/x/sys v0.41.0

replace github.com/pkg/term => github.com/pkg/term v1.1.0

require (
	github.com/VividCortex/ewma v1.2.0 // indirect
	github.com/cheggaaa/pb/v3 v3.1.4 // indirect
	github.com/clbanning/mxj v1.8.5-0.20200714211355-ff02cfb8ea28 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/emicklei/go-restful/v3 v3.12.2 // indirect
	github.com/fxamacker/cbor/v2 v2.9.0 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-openapi/jsonpointer v0.21.0 // indirect
	github.com/go-openapi/jsonreference v0.20.2 // indirect
	github.com/go-openapi/swag v0.23.0 // indirect
	github.com/google/gnostic-models v0.7.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/josharian/intern v1.0.0 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/kballard/go-shellquote v0.0.0-20180428030007-95032a82bc51 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.21 // indirect
	github.com/mattn/go-runewidth v0.0.20 // indirect
	github.com/mattn/go-tty v0.0.5 // indirect
	github.com/mgutz/ansi v0.0.0-20200706080929-d51e80ef957d // indirect
	github.com/mitchellh/mapstructure v1.5.1-0.20220423185008-bf980b35cac4 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pkg/term v1.2.0-beta.2 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/rogpeppe/go-internal v1.14.1 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.yaml.in/yaml/v2 v2.4.3 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/net v0.52.0 // indirect
	golang.org/x/oauth2 v0.30.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/text v0.36.0 // indirect
	golang.org/x/time v0.9.0 // indirect
	google.golang.org/protobuf v1.36.8 // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	huaweicloud.com/cce/cce-utils v1.0.299 // indirect
	huaweicloud.com/cce/commons/cce-apis v1.0.279 // indirect
	huaweicloud.com/cce/commons/go-encrypt v1.0.6 // indirect
	huaweicloud.com/cce/commons/gophercloud v1.0.8 // indirect
	huaweicloud.com/cce/commons/violin v1.0.96 // indirect
	huaweicloud.com/cmp/ccms/ccms-sdk/ccms-go-sdk v1.13.0 // indirect
	huaweicloud.com/obs/obs-sdk-go v1.25.3-202503121040 // indirect
	huaweicloud.com/wushan/core v1.20.1 // indirect
	huaweicloud.com/wushan/extension/cache v1.20.1 // indirect
	huaweicloud.com/wushan/extension/circuitbreaker v1.20.1 // indirect
	huaweicloud.com/wushan/extension/governance/connectivity v1.20.1 // indirect
	huaweicloud.com/wushan/extension/ha v1.20.1 // indirect
	huaweicloud.com/wushan/extension/retry v1.20.1 // indirect
	huaweicloud.com/wushan/integration/akskclient v1.20.1 // indirect
	huaweicloud.com/wushan/integration/ccms v1.20.1 // indirect
	huaweicloud.com/wushan/integration/cma v1.20.1 // indirect
	huaweicloud.com/wushan/integration/iam v1.20.1 // indirect
	huaweicloud.com/wushan/integration/util/hacma v1.20.1 // indirect
	k8s.io/api v0.35.3 // indirect
	k8s.io/apimachinery v0.35.3 // indirect
	k8s.io/client-go v0.35.3 // indirect
	k8s.io/klog/v2 v2.130.1 // indirect
	k8s.io/kube-openapi v0.0.0-20250910181357-589584f1c912 // indirect
	k8s.io/utils v0.0.0-20251002143259-bc988d571ff4 // indirect
	sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
	sigs.k8s.io/structured-merge-diff/v6 v6.3.0 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)
