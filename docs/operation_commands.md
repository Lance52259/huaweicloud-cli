# 云服务命令

## 获取云服务列表

执行 `hcloud --help` 查看CLI的使用方法及支持的云服务列表。

```bash
hcloud --help
```

## 获取云服务的操作列表

执行 `hcloud <service>` 查看指定云服务的operation列表。例如查看`VPC`云服务的operation列表：

```bash
hcloud VPC --help
```

## 查看指定云服务API的详情信息

执行 `hcloud <service> <operation> --help` 查看指定云服务API的详情信息。例如查看`VPC`云服务中Operation为`CreateVpc/v2`的API详情：

```bash
hcloud VPC CreateVpc/v2 --help
```

## 调用指定云服务API

执行 `hcloud <service> <operation> [--参数名=参数值] ...` 调用指定云服务 API。命令中需要传递的参数可分为两类：

- **系统参数**：带 `--cli-` 前缀的参数，用于指定配置项、认证、区域等。系统参数列表见 [common-params.md](common-params.md)。
- **API 参数**：API 详情返回的 `Params` 下参数，直接以 `--参数名=参数值` 传入。其中区域可用系统参数 `--cli-region` 传递；`--project_id` 可用系统参数 `--cli-project-id` 替代。

调用云服务 API 可以通过以下途径传递不同的参数：

### 1. 用户配置项传系统参数

使用 `hcloud configure set --cli-profile=profileName` 命令将认证、区域、项目等较为固定的参数写入用户配置文件中名为 `profileName` 的配置项中；
然后在调用指定云服务 API 时可以通过 `hcloud <service> <operation> --cli-profile=profileName` 命令指定使用名为 `profileName` 的配置项。

例如：将常用的资源所属区域及 AKSK 认证信息配置写入到用户配置文件中名为 `prod` 的配置项中；然后用 `prod` 配置项去调用 `VPC` 云服务下 Operation `ListVpcs/v2` 对应的 API。

```bash
hcloud configure set --cli-profile=prod --cli-region=cn-north-4 --cli-mode=AKSK --cli-access-key=your_hw_access_key --cli-secret-key=your_hw_secret_key
hcloud VPC ListVpcs/v2 --cli-profile=prod
```

> **Note**：当用户有多个不同账号或区域资源需要管理时，可以设置多个不同的 `profileName` 并在调用 API 时指定 `profileName` 使用不同的配置参数。

更多配置参数设置参考 [system_commands.md 中的 configure set 章节](system_commands.md#configure-set)。

### 2. JSON 文件传递 API 参数

执行 `hcloud <service> <operation> --skeleton` 可以获取指定云服务操作请求 API 的输入参数 Json 文件骨架；
按 Json 文件骨架中的填写要求填写对应参数后保存；
执行 `hcloud <service> <operation> --cli-jsonInput=xxxx.json` 可以将 API 的输入参数通过保存后的 Json 文件传入。

例如：获取 `VPC` 云服务中 Operation `CreateVpc/v2` API 请求需要的 Json 骨架文件，填写 Json 文件后，使用 Json 文件发起对应的 API 请求，步骤如下：

1. 执行 `hcloud VPC CreateVpc/v2 --skeleton` 获取请求 API 需要的输入参数 Json 文件骨架

```bash
hcloud VPC CreateVpc/v2 --skeleton
```

2. 根据骨架文件中的参数描述信息填写需要的参数值后保存 Json 文件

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
--------------------------------- 骨架填写完成后,请删除此行及下列参数描述信息: ---------------------------------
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

3. 使用保存后的 Json 文件作为输入发起 API 调用：

```bash
hcloud VPC CreateVpc/v2 --cli-profile=prod --cli-jsonInput=CreateVpc_v2.json
```

### 3. 命令中直接传参

`hcloud <service> <operation> [--参数名=参数值] ...` 命令可以传递任何类型的参数（系统参数与 API 参数均可直接传入）。

> 不同传参方式中的同名参数，参数取值优先级：Json 中参数值 > 命令中参数值 > 配置型参数值。即使用 `--cli-jsonInput` 时，Json 文件提供的参数优先于命令中直接传入的同名参数；未使用 `--cli-jsonInput` 时，命令中参数值优先于配置项中参数值。
