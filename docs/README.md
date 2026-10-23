# 云服务命令

本文档介绍 `hcloud` 云服务命令的使用方法，涵盖获取云服务列表，获取指定云服务的操作列表，查看指定云服务操作的API详情，
以及如何通过配置项、JSON文件、命令行等方式传参调用指定的云服务API。

## 获取云服务列表

执行 `hcloud --help` 查看 CLI 的使用方法及已支持的云服务列表，响应中`可用服务`后即已支持的云服务列表。

```bash
hcloud --help
```

## 获取指定云服务的操作列表

执行 `hcloud <云服务> --help` 查看指定云服务的操作列表。
例如查看 `VPC` 云服务的操作列表：

```bash
hcloud VPC --help
```

## 查看指定云服务操作的API详情

执行 `hcloud <云服务> <操作> --help` 查看指定云服务操作的API详情。
例如查看 `VPC` 云服务中操作为 `CreateVpc/v2` 的API详情：

```bash
hcloud VPC CreateVpc/v2 --help
```

## 传参调用指定云服务API

执行 `hcloud <云服务> <操作> [--参数名=参数值] ...` 调用指定云服务API。
云服务命令中传递的参数可分为[全局参数](#全局参数)与[操作参数](#操作参数)两类。

### 全局参数

全局参数是指对所有云服务命令都通用有效的参数，其参数名均以 `--cli-` 为前缀，下表列出全部全局参数。

> **注意**：
> - "配置化字段"列表示该全局参数可通过 `configure set` 命令写入用户配置文件中对应的字段名，留空表示不支持写入配置文件，仅在当前命令中生效。
> - `--cli-profile` 用于选择生效的配置项：
    >   - 指定 `--cli-profile=xxx`：使用名为 `xxx` 的配置项，`configure set` 时新增或修改 `xxx` 配置项并将其设为当前配置项；
>   - 未指定：使用当前配置项（默认 `default`，每次执行 `configure set` 后更新为最近设置的配置项）。
> - 参数取值优先级：**命令行参数 > 配置文件参数**，未传入的命令行参数使用配置值。

| 分类 | 参数 | 类型 | 说明 | 配置化字段              |
| --- | --- | --- | --- |--------------------|
| IAM 认证 | `--cli-mode` | string | 认证模式：AKSK/ecsAgency/SSO/AssumeRole | `mode`             |
| | `--cli-access-key` | string | AK/SK 模式时需要的 Access Key，可使用 `configure set` 配置在文件中 | `accessKeyId`      |
| | `--cli-secret-key` | string | AK/SK 模式时需要的 Secret Access Key，可使用 `configure set` 配置在文件中 | `secretAccessKey`  |
| | `--cli-security-token` | string | 用户获取的临时 Token，必须与临时 AK/SK 同时使用 | `securityToken`    |
| | `--cli-x-auth-token` | string | Token 认证时的 Token | `xAuthToken`       |
| | `--cli-username` | string | IAM 用户名（Account 认证模式） |                    |
| | `--cli-password` | string | IAM 用户密码（Account 认证模式） |                    |
| | `--cli-domain` | string | IAM 用户所属账号名（Account 认证模式） |                    |
| | `--cli-auth-type` | string | 指定 AKSK 的签名方式，仅在需指定特殊签名算法时使用 | `authType`         |
| | `--cli-warning` | boolean | 是否提示 Warning 信息：true / false | `warning`          |
| | `--cli-agree-privacy-statement` | boolean | 是否同意隐私声明：true / false | `agreePrivacy`     |
| SSO 认证 | `--cli-sso-start-url` | string | 用户门户 URL，由管理员开通 IAM 身份中心后生成 |                    |
| | `--cli-sso-region` | string | 开通 IAM 身份中心实例所在的区域 |                    |
| | `--cli-sso-account-name` | string | 账号名 |                    |
| | `--cli-sso-permission-set-name` | string | 权限集名称 |                    |
| 区域与接入点 | `--cli-region` | string | 当前可调用的区域。若命令中未输入，将使用当前配置项中的 cli-region | `region`           |
| | `--cli-endpoint` | string | 自定义请求域名 |                    |
| 项目与租户 | `--cli-project-id` | string | 项目 ID。若命令中未输入，将根据认证信息获取或使用配置项中的 cli-project-id | `projectId`        |
| | `--cli-domain-id` | string | 账号 ID | `domainId`         |
| | `--cli-x-project-id` | string | 项目 ID，用于认证鉴权 |                    |
| 配置项与模式 | `--cli-profile` | string | 指定生效的配置项名称（详见上方注意） | `name`             |
| | `--cli-source-profile` | string | 保存被委托方认证信息的配置项 | `sourceProfile`    |
| 委托 | `--cli-agency-name` | string | 委托名称，必须与 cli-agency-domain-id 或 cli-agency-domain-name 同时使用 | `agencyName`       |
| | `--cli-agency-domain-id` | string | 委托方的账号 ID，必须与 cli-agency-name 同时使用 | `agencyDomainId`   |
| | `--cli-agency-domain-name` | string | 委托方的账号名称，必须与 cli-agency-name 同时使用 | `agencyDomainName` |
| 输出 | `--cli-output` | string | 输出格式：json / table / tsv |                    |
| | `--cli-query` | string | 筛选响应数据的 JMESPath 路径 |                    |
| | `--cli-output-rows` | string | 表格输出行筛选 |                    |
| | `--cli-output-cols` | string | 表格输出列筛选 |                    |
| | `--cli-output-num` | boolean | table 输出时，是否打印行号 |                    |
| | `--cli-json-filter` | string | json 输出过滤 |                    |
| 连接与超时 | `--cli-read-timeout` | integer | I/O 超时时间（秒），min=1，默认值 10 | `readTimeout`      |
| | `--cli-connect-timeout` | integer | 请求连接超时时间（秒），min=1，默认值 5 | `connectTimeout`   |
| | `--cli-retry-count` | integer | 请求连接重试次数，min=0，max=5，默认值 0 | `retryCount`       |
| | `--cli-skip-secure-verify` | boolean | 是否跳过 HTTPS 请求证书验证（不建议）：true / false | `skipSecureVerify` |
| 请求输入 | `--cli-jsonInput` | file | 通过 JSON 文件传入请求参数（含 path/query/body/header/formData/cookie 分区） |                    |
| | `--cli-waiter` | string | 结果轮询，参数应为 JSON 格式并使用双引号包裹，示例：--cli-waiter={"expr":"字段JMESPath","to":"目标值","timeout":180} |                    |
| 其他 | `--cli-lang` | string | 语言：cn / en |                    |
| | `--cli-custom` | boolean | 是否操作 custom 参数：true / false | `customParam`      |
| | `--help` | boolean | 查看命令帮助信息 |                    |
| | `--debug` | boolean | 显示调试信息 |                    |
| | `--dryrun` | boolean | 执行校验后打印请求报文，跳过实际运行 |                    |
| | `--skeleton` | boolean | 生成 JSON 格式的 API 入参骨架 |                    |
| | `--interactive` | boolean | 进入交互式模式 |                    |

### 操作参数

操作参数是指调用 `hcloud <云服务> <操作> --help` 查看指定云服务操作的API详情中 `Params` 下的参数。

### 传参方式

#### 使用配置项传参

使用 `hcloud configure set --cli-profile=profileName` 命令将支持写入配置文件的全局参数写入名为 `profileName` 的配置项中；
调用 API 时通过 `hcloud <云服务> <操作> --cli-profile=profileName` 指定使用该配置项获取对应全局参数。

例如：将常用资源所属区域及认证信息写入名为 `prod` 的配置项，然后用 `prod` 调用 `VPC` 云服务中操作 `ListVpcs/v2` 对应的 API。

```bash
hcloud configure set --cli-profile=prod --cli-region=cn-north-4 --cli-mode=AKSK --cli-access-key=your_hw_access_key --cli-secret-key=your_hw_secret_key
hcloud VPC ListVpcs/v2 --cli-profile=prod
```

> **Note**：当需要管理多个不同账号或区域资源时，可设置多个 `profileName`，并在调用 API 时指定 `profileName` 使用不同的配置参数。

#### 使用JSON文件传参

执行 `hcloud <云服务> <操作> --skeleton` 获取JSON文件骨架包含调用API所需的所有操作参数；
按骨架文件中的参数描述信息填写参数值后保存JSON；
再执行 `hcloud <云服务> <操作> --cli-jsonInput=xxxx.json` 通过保存的 JSON文件传入操作参数。

例如：获取 `VPC` 云服务中操作 `CreateVpc/v2` 的 JSON骨架文件，填写后使用 JSON文件发起 API 请求，步骤如下：

1. **获取操作参数JSON骨架**

执行 `hcloud VPC CreateVpc/v2 --skeleton` 获取包含请求 API 需要的操作参数的JSON骨架文件：

```bash
hcloud VPC CreateVpc/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```text
{
	"path": {
		"project_id": ""
	},
	"body": {
		"vpc": {
			"block_service_endpoint_states": "",
			"cidr": "",
			"description": "",
			"enable_network_address_usage_metrics": false,
			"enterprise_project_id": "0",
			"name": "",
			"tags": [
				""
			]
		}
	}
}
--------------------------------- 骨架填写完成后，请删除此行及下列参数描述信息 ---------------------------------
{
	"path": {
		"project_id": {
			"Required": true,
			"ParamType": "string",
			"Usage": "项目ID",
			"Pattern": "[0-9a-fA-F]{32}"
		}
	},
	"body": {
		"vpc": {
			"block_service_endpoint_states": {
				"Required": false,
				"ParamType": "string",
				"Usage": "功能说明：默认情况下，VPC中的资源可以通过内网访问服务终结点。开启该项后，VPC将无法通过内网访问服务终结点，请谨慎操作。\n无法访问以下云服务：容器镜像服务SWR、云日志服务LTS、企业主机安全HSS、应用运维管理AOM、应用性能管理APM、对象存储服务OBS、API网关APIG。\n取值范围：\noff：代表禁用。\non：代表开启。"
			},
			"cidr": {
				"Required": false,
				"ParamType": "string",
				"Usage": "功能说明：虚拟私有云下可用子网的范围\n取值范围：\n- 10.0.0.0/8 ~ 10.255.255.240/28\n- 172.16.0.0/12 ~ 172.31.255.240/28\n- 192.168.0.0/16 ~ 192.168.255.240/28\n约束：必须是ipv4 cidr格式，例如:192.168.0.0/16"
			},
			"description": {
				"Required": false,
				"ParamType": "string",
				"Usage": "功能说明：虚拟私有云的描述\n取值范围：0-255个字符，不能包含“<”和“>”。",
				"MaxLength": 255
			},
			"enable_network_address_usage_metrics": {
				"Required": false,
				"ParamType": "boolean",
				"Usage": "功能说明：是否开启VPC内所有子网的IPv4地址使用量指标监控。\n取值范围：\ntrue：开启\nfalse：不开启"
			},
			"enterprise_project_id": {
				"Required": false,
				"ParamType": "string",
				"Usage": "功能说明：企业项目ID。创建虚拟私有云时，给虚拟私有云绑定企业项目ID。\n取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。\n默认值：\"0\"",
				"Default": "0"
			},
			"name": {
				"Required": false,
				"ParamType": "string",
				"Usage": "功能说明：虚拟私有云名称\n取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）\n约束：如果名称不为空，则同一个租户下的名称不能重复",
				"MaxLength": 64
			},
			"tags": [
				{
					"Required": false,
					"ParamType": "string",
					"Usage": "功能说明：VPC资源标签。创建VPC时，给VPC添加资源标签。\n取值范围：最大10个标签, key：标签名称; value：标签值。\n格式：[key*value]，每一个标签的key和value之间用*连接"
				}
			]
		}
	}
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON文件作为输入发起 API 调用：

```bash
hcloud VPC CreateVpc/v2 --cli-profile=prod --cli-jsonInput=CreateVpc_v2.json
```

#### 直接传参

`hcloud <云服务> <操作> [--参数名=参数值] ...` 命令可以传递任何类型的参数，全局参数与操作参数均可直接传入。

> **Note**：不同传参方式中的同名参数，取值优先级为：JSON文件参数值 > 命令中参数值 > 配置型参数值。
> 即使用 `--cli-jsonInput` 时，JSON文件提供的参数优先于命令中直接传入的同名参数；
> 未使用 `--cli-jsonInput` 时，命令中参数值优先于配置项中参数值。

## 已支持的云服务操作使用文档

本节列出已支持的云服务，并提供各云服务支持的操作及其调用示例，便于查阅CLI调用具体云服务操作命令的用法。