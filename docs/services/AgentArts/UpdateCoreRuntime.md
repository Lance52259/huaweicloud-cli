# UpdateCoreRuntime

该接口用于根据Agent运行时ID修改对应的Agent运行时的配置信息，支持修改Agent镜像，网络配置，运行时委托，环境变量，可观测配置。该接口每次调用会生成一个新的运行时版本（更新tags除外）。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/runtimes/{{runtime_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --runtime_id
    required    string    path    运行时ID，用于唯一标识一个Agent运行时实例。
  --artifact_source.commands.[N]
    optional    array<string>    body    **参数解释**:
    启动镜像的命令，示例：python main.py --port=8080。
    **约束限制**:
    不涉及。
    **取值范围**:
    最多 10 个元素，每个元素长度为 1 - 256 个字符。
    **默认取值**:
    不涉及。
  --artifact_source.swr_instance_id
    optional    string    body    **参数解释**:
    SWR企业版实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值**:
    不涉及。
  --artifact_source.url
    optional    string    body    **参数解释**:
    Agent镜像地址，用于运行时拉取镜像启动Agent服务，可以通过SWR控制台以及SWR的镜像查询接口获取对应的镜像地址。
    **约束限制**:
    必须是一个有效的SWR镜像地址。
    **取值范围**:
    长度为 1 - 2048 个字符。
    **默认取值**:
    不涉及。
  --description
    optional    string    body    **参数解释**:
    版本描述信息。
  --environment_variables.[N].key
    optional    string    body    **参数解释**:
    环境变量键。
    **约束限制**:
    不涉及。
    **取值范围**:
    必须以字母开头，由英文字母、数字、下划线和点号组成，长度为 1 - 512 个字符。
    **默认取值**:
    不涉及。
  --environment_variables.[N].value
    optional    string    body    **参数解释**:
    环境变量值。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为 0 - 1048576 个字符。
    **默认取值**:
    不涉及。
  --execution_agency_name
    optional    string    body    **参数解释**：
    运行时委托名称。
    **取值范围**：
    长度为 1 - 64 个字符。
  --invoke_config.port
    optional    integer    body    **参数解释**:
    智能体运行时监听的端口号，默认值8080。
    **取值范围**:
    1 - 65535
  --invoke_config.protocol
    optional    string    body    **参数解释**:
    智能体运行时支持的协议类型，默认值HTTP。
  --observability.logs.enabled
    optional    boolean    body    **参数解释**:
    是否开启日志采集，默认为false。
    - 未开启，托管运行时过程产生的日志无法上报至云日志服务(LTS)。
    - 开启后，托管运行时过程产生的日志会上报云日志服务(LTS)。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true
    - false
    **默认值**:
    false
  --observability.logs.group_id
    optional    string    body    **参数解释**:
    日志组ID，可以通过LTS的控制台页面或者LTS日志组查询接口获取。
    **约束限制**:
    与日志流ID配套使用，需同时填写或同时缺省。
    **取值范围**:
    长度为 1 - 64 个字符。
    **默认值**:
    无。
  --observability.logs.project_id
    optional    string    body    **参数解释**:
    日志流所在项目ID，可以访问我的凭据控制台页面获取对应的项目ID或者通过IAM的项目查询接口获取。
    **约束限制**:
    与日志组ID配套使用，需同时填写或同时缺省。
    **取值范围**:
    长度为 1 - 64 个字符。
    **默认值**:
    不涉及。
  --observability.logs.stream_id
    optional    string    body    **参数解释**:
    日志流ID，可以通过LTS的控制台页面或者LTS日志流查询接口获取。
    **约束限制**:
    与日志组ID配套使用，需同时填写或同时缺省。
    **取值范围**:
    长度为 1 - 64 个字符。
    **默认值**:
    无。
  --observability.metrics.enabled
    optional    boolean    body    **参数解释**:
    是否开启自定义指标采集，默认为false。
    - 未开启，托管运行时过程产生的自定义指标无法上报至应用运维管理服务(AOM)。
    - 开启后，托管运行时过程产生的自定义指标会上报应用运维管理服务(AOM)。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true
    - false
    **默认值**:
    false
  --observability.metrics.instance_id
    optional    string    body    **参数解释**:
    自定义指标实例ID。可以通过AOM的Prometheus监控 > 实例列表页面获取实例ID，或者通过AOM的实例查询接口获取。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为 1 - 64 个字符。
    **默认取值**:
    不涉及。
  --observability.tracing.enabled
    optional    boolean    body    **参数解释**:
    是否开启调用链采集，默认为false。
    - 未开启，托管运行时过程产生的调用链数据无法上报至应用性能管理服务(APM)。
    - 开启后，托管运行时过程产生的调用链数据会上报应用性能管理服务(APM)。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true
    - false
    **默认值**:
    false
  --observability.tracing.service_group
    optional    string    body    **参数解释**:
    调用链服务应用名。
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为 1 - 64 个字符。
    **默认取值**:
    不涉及。
  --storage_config.sfs_turbo.[N].mount_path
    optional    string    body    **参数解释**:
    挂载到运行时的目录路径。
  --storage_config.sfs_turbo.[N].read_only
    optional    boolean    body    **参数解释**:
    是否以只读方式挂载。
  --storage_config.sfs_turbo.[N].sfs_path
    optional    string    body    **参数解释**:
    SFS Turbo存储的目录路径。
  --storage_config.sfs_turbo.[N].sfs_turbo_id
    optional    string    body    **参数解释**:
    SFS Turbo实例ID。
  --tags.[N].key
    optional    string    body    **参数解释**:
    标签键。
  --tags.[N].value
    optional    string    body    **参数解释**:
    标签值。
  --version
    optional    string    body    **参数解释**:
    版本名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateCoreRuntime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreRuntime --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "artifact_source": {
      "commands": [
        {}
      ],
      "swr_instance_id": "a8f6b2e1-2222-2222-2222-123456789012",
      "url": "swr.cn-north-7.myhuaweicloud.com/agentrun/ai-assistant:v1.0.0"
    },
    "description": "新增对话历史功能，优化响应速度",
    "environment_variables": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "execution_agency_name": "default-agency",
    "invoke_config": {
      "port": 8080,
      "protocol": "HTTP"
    },
    "observability": {
      "logs": {
        "enabled": true,
        "group_id": "xx-xx",
        "project_id": "end_user_lts_project",
        "stream_id": "end_user_lts_stream"
      },
      "metrics": {
        "enabled": true,
        "instance_id": "xx-xx"
      },
      "tracing": {
        "enabled": true,
        "service_group": "app-user"
      }
    },
    "storage_config": {
      "sfs_turbo": [
        {
          "mount_path": "/mnt/kb",
          "read_only": false,
          "sfs_path": "/shared/knowledge_base",
          "sfs_turbo_id": "a8f6b2e1-1111-1111-1111-123456789012"
        }
      ]
    },
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "version": "v1"
  },
  "path": {
    "runtime_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateCoreRuntime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**:
    AgentRuntime唯一标识。
  description
    string    **参数解释**:
    描述信息。
  name
    string    **参数解释**:
    Agent名称。
  latest_version
    string    **参数解释**:
    最新版本名称。
  created_at
    string    **参数解释**:
    创建时间。
  agent_gateway_id
    string    **参数解释**:
    Agent Gateway ID。
  updated_at
    string    **参数解释**:
    最后更新时间。
  workload_identity_urn
    string    **参数解释**:
    Identity URN。
  tags.[N].key
    string    **参数解释**:
    标签键。
  tags.[N].value
    string    **参数解释**:
    标签值。
  arch
    string    **参数解释**:
    运行时架构。
    **取值范围**:
    arm64、x86_64
  version_detail.version
    string    **参数解释**:
    版本名称，默认为v1、v2自增长，用户也可自定义。
    **取值范围**:
    以小写字母或数字开头，以小写字母或数字结尾，可以包含小写字母、数字和中划线，长度为2-24个字符。
  version_detail.description
    string    **参数解释**:
    版本描述（创建/更新版本时可选）。
    **取值范围**:
    长度为 0 - 4096 个字符。
  version_detail.created_at
    string    **参数解释**:
    创建时间（系统自动生成，UTC时区）。
    **取值范围**:
    不涉及。
  version_detail.updated_at
    string    **参数解释**:
    最近更新时间（系统自动生成，版本更新/标签修改时刷新）。
    **取值范围**:
    不涉及。
  version_detail.artifact_source.url
    string    **参数解释**:
    Agent镜像地址，用于运行时拉取镜像启动Agent服务。
    **取值范围**:
    长度为 1 - 2048 个字符。
  version_detail.artifact_source.commands.[N]
    array<string>    **参数解释**:
    启动镜像的命令。
    **取值范围**:
    最多 10 个元素，每个元素长度为 1 - 256 个字符。
  version_detail.artifact_source.swr_instance_id
    string    **参数解释**:
    SWR企业版实例ID。
    **取值范围**:
    匹配标准的UUID格式。
  version_detail.network_config.network_mode
    string    **参数解释**:
    出站网络类型。
    **取值范围**:
    - PUBLIC: 表示公网出口。
    - VPC: 表示虚拟私有云出口。
  version_detail.network_config.vpc_config.vpc_id
    string    **参数解释**:
    VPC ID。
    **取值范围**:
    匹配标准的UUID格式。
  version_detail.network_config.vpc_config.subnet_id
    string    **参数解释**:
    子网ID。
    **取值范围**:
    匹配标准的UUID格式。
  version_detail.network_config.vpc_config.security_group_ids.[N]
    array<string>    **参数解释**:
    VPC关联的安全组ID。
    **取值范围**:
    匹配标准的UUID格式。
  version_detail.environment_variables.[N].key
    string    **参数解释**:
    环境变量键。
    **取值范围**:
    必须以字母开头，由英文字母、数字、下划线和点号组成，长度为 1 - 512 个字符。
  version_detail.environment_variables.[N].value
    string    **参数解释**:
    环境变量值。
    **取值范围**:
    长度为 0 - 1048576 个字符。
  version_detail.invoke_config.port
    integer    **参数解释**:
    智能体运行时监听的端口号，用于接收外部请求，默认值8080。
    **约束限制**:
    不涉及。
    **取值范围**:
    1 - 65535
    **默认值**:
    8080
  version_detail.invoke_config.protocol
    string    **参数解释**:
    智能体运行时支持的协议类型，默认值HTTP。
    - HTTP: HTTP协议
    - MCP: MCP协议
    **约束限制**:
    不涉及。
    **取值范围**:
    长度为 1 - 4 个字符。允许的值为：
    - HTTP
    - MCP
    **默认值**:
    HTTP
  version_detail.invoke_config.file_transfer_config.enabled
    boolean    **参数解释**:
    是否开启文件上传/下载功能，默认为false。
    - 未开启，智能体运行时将不对外提供文件上传/下载的API接口。
    - 开启后，智能体运行时将提供文件上传/下载的API接口。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true
    - false
    **默认值**:
    false
  version_detail.invoke_config.url_match_type
    string    **参数解释**:
    智能体运行时调用URL的匹配模式。
    **取值范围**:
    - ACCURATE_MATCH
    - PREFIX_MATCH
  version_detail.observability.logs.enabled
    boolean    **参数解释**:
    是否开启日志采集，默认为false。
  version_detail.observability.logs.group_id
    string    **参数解释**:
    日志组ID。
  version_detail.observability.logs.stream_id
    string    **参数解释**:
    日志流ID。
  version_detail.observability.logs.project_id
    string    **参数解释**:
    日志流所在项目ID。
  version_detail.observability.metrics.enabled
    boolean    **参数解释**:
    是否开启自定义指标采集，默认为false。
  version_detail.observability.metrics.instance_id
    string    **参数解释**:
    自定义指标实例ID。
  version_detail.observability.tracing.enabled
    boolean    **参数解释**:
    是否开启调用链采集，默认为false。
  version_detail.observability.tracing.service_group
    string    **参数解释**:
    调用链服务应用名。
  version_detail.storage_config.sfs_turbo.[N].sfs_turbo_id
    string    **参数解释**:
    SFS Turbo实例ID。
  version_detail.storage_config.sfs_turbo.[N].sfs_path
    string    **参数解释**:
    SFS Turbo存储的目录路径。
  version_detail.storage_config.sfs_turbo.[N].mount_path
    string    **参数解释**:
    挂载到运行时的目录路径。
  version_detail.storage_config.sfs_turbo.[N].read_only
    boolean    **参数解释**:
    是否以只读方式挂载。
  version_detail.health_config.enabled
    boolean    **参数解释**:
    是否开启自定义的预热和健康检查配置。
  version_detail.health_config.port
    integer    **参数解释**:
    健康检查探测的端口号。
  version_detail.health_config.warm_up_probe.initial_delay_seconds
    integer    **参数解释**:
    容器启动后多少秒开始探测
  version_detail.health_config.warm_up_probe.timeout_seconds
    integer    **参数解释**:
    探测超时时间（秒）
  version_detail.health_config.warm_up_probe.period_seconds
    integer    **参数解释**:
    探测间隔（秒）
  version_detail.health_config.warm_up_probe.success_threshold
    integer    **参数解释**:
    探测连续成功次数阈值
  version_detail.health_config.warm_up_probe.failure_threshold
    integer    **参数解释**:
    探测连续失败次数阈值
  version_detail.health_config.warm_up_probe.failure_threshold_seconds
    integer    **参数解释**:
    就绪检查连续失败时长阈值（秒）
  version_detail.health_config.warm_up_probe.initial_delay_milliseconds
    integer    **参数解释**:
    开始探测的延迟检查时间（毫秒）
  version_detail.health_config.warm_up_probe.timeout_milliseconds
    integer    **参数解释**:
    探测超时时间（毫秒）
  version_detail.health_config.warm_up_probe.period_milliseconds
    integer    **参数解释**:
    探测间隔（毫秒）
  version_detail.health_config.liveness_probe.initial_delay_seconds
    integer    **参数解释**:
    容器启动后多少秒开始探测
  version_detail.health_config.liveness_probe.timeout_seconds
    integer    **参数解释**:
    探测超时时间（秒）
  version_detail.health_config.liveness_probe.period_seconds
    integer    **参数解释**:
    探测间隔（秒）
  version_detail.health_config.liveness_probe.success_threshold
    integer    **参数解释**:
    探测连续成功次数阈值
  version_detail.health_config.liveness_probe.failure_threshold
    integer    **参数解释**:
    探测连续失败次数阈值
  version_detail.health_config.liveness_probe.failure_threshold_seconds
    integer    **参数解释**:
    就绪检查连续失败时长阈值（秒）
  version_detail.health_config.liveness_probe.initial_delay_milliseconds
    integer    **参数解释**:
    开始探测的延迟检查时间（毫秒）
  version_detail.health_config.liveness_probe.timeout_milliseconds
    integer    **参数解释**:
    探测超时时间（毫秒）
  version_detail.health_config.liveness_probe.period_milliseconds
    integer    **参数解释**:
    探测间隔（毫秒）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_gateway_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "arch": "arm64",
  "created_at": "string",
  "description": "首版本",
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "latest_version": "prod",
  "name": "helloAgent",
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "updated_at": "string",
  "version_detail": {
    "artifact_source": {
      "commands": [
        "python",
        "main.py",
        "--port=8080"
      ],
      "swr_instance_id": "a8f6b2e1-2222-2222-2222-123456789012",
      "url": "swr.cn-north-7.myhuaweicloud.com/agentrun/ai-assistant:v1.0.0"
    },
    "created_at": "2024-05-20T14:30:00Z",
    "description": "优化日志上报格式，新增环境变量DEBUG_MODE",
    "environment_variables": [
      {
        "key": "PORT",
        "value": "8080"
      },
      {
        "key": "DEBUG_MODE",
        "value": "false"
      },
      {
        "key": "LOG_LEVEL",
        "value": "INFO"
      }
    ],
    "health_config": {
      "enabled": false,
      "liveness_probe": {
        "failure_threshold": 0,
        "failure_threshold_seconds": 0,
        "initial_delay_milliseconds": 0,
        "initial_delay_seconds": 0,
        "period_milliseconds": 0,
        "period_seconds": 0,
        "success_threshold": 0,
        "timeout_milliseconds": 1,
        "timeout_seconds": 1
      },
      "port": 8080,
      "warm_up_probe": {
        "failure_threshold": 0,
        "failure_threshold_seconds": 0,
        "initial_delay_milliseconds": 0,
        "initial_delay_seconds": 0,
        "period_milliseconds": 0,
        "period_seconds": 1,
        "success_threshold": 0,
        "timeout_milliseconds": 1,
        "timeout_seconds": 1
      }
    },
    "invoke_config": {
      "file_transfer_config": {
        "enabled": true
      },
      "port": 8080,
      "protocol": "HTTP",
      "url_match_type": "ACCURATE_MATCH"
    },
    "network_config": {
      "network_mode": "VPC",
      "vpc_config": {
        "security_group_ids": [
          "a6f126ca-cb81-4323-9597-72eee3de4439"
        ],
        "subnet_id": "2e79ba05-8e10-41f6-9650-00fea3ca24cc",
        "vpc_id": "1a2ac6ec-c5ae-40f9-9677-bd73f37c0de5"
      }
    },
    "observability": {
      "logs": {
        "enabled": true,
        "group_id": "xx-xx",
        "project_id": "end_user_lts_project",
        "stream_id": "end_user_lts_stream"
      },
      "metrics": {
        "enabled": true,
        "instance_id": "xx-xx"
      },
      "tracing": {
        "enabled": true,
        "service_group": "app-user"
      }
    },
    "storage_config": {
      "sfs_turbo": [
        {
          "mount_path": "/mnt/kb",
          "read_only": false,
          "sfs_path": "/shared/knowledge_base",
          "sfs_turbo_id": "a8f6b2e1-1111-1111-1111-123456789012"
        }
      ]
    },
    "updated_at": "2024-05-21T09:15:00Z",
    "version": "v1"
  },
  "workload_identity_urn": "xxxxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.03000404",
  "error_msg": "资源不存在：runtime_id为xxx的资源未找到"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.03000409",
  "error_msg": "资源冲突：已存在同名资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
