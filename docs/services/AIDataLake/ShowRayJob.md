# ShowRayJob

查看Ray作业详情。本接口为同步接口，当前查看Ray作业详情请求下发成功后会返回结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/ray-jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowRayJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：Job名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的英文字母、数字、中划线。
    **默认取值**：不涉及。
  name
    string    **参数解释**：Job名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的英文字母、数字、中划线的组合。
    **默认取值**：不涉及。
  endpoint_name
    string    **参数解释**：端点名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符。包含小写字母、数字、中划线的组合。字母开头、字母或数字结尾。
    **默认取值**：不涉及。
  config
    string    **参数解释**：Ray作业类型的配置信息。key为配置项名称，value为配置项值。
    **约束限制**：不涉及。
  config.entrypoint
    string    **参数解释**：运行作业主脚本。
    **约束限制**：不涉及。
    **取值范围**：长度为1~102400个字符。
    **默认取值**：不涉及。
  config.job_config
    string    -
  config.job_config.raycluster_endpoint_name.[N]
    array<string>    **参数解释**：作业将运行的Ray集群端点列表，可设置多个。
    **约束限制**：不涉及。
    **取值范围**：每个元素最小长度1，最大长度63。
    **默认取值**：不涉及。
  config.job_config.task_resources.[N]
    array<string>    **参数解释**：资源类型可以包括：NPU、CPU、GPU、MEM。
    **约束限制**：不涉及。
    **取值范围**：最小长度3，最大长度3。
    **默认取值**：不涉及。
  config.runtime_env
    string    -
  config.runtime_env.working_dir
    string    **参数解释**：代码将在其中运行的工作目录。
    **约束限制**：必须是远程URI，如OBS路径。
    **取值范围**：最小长度1，最大长度2048。
    **默认取值**：不涉及。
  config.runtime_env.pip.[N]
    array<string>    **参数解释**：pip软件包项。
    **约束限制**：不涉及。
    **取值范围**：最小长度1，最大长度127。
    **默认取值**：不涉及。
  config.runtime_env.env_vars.{*}
    string    **参数解释**：要设置的环境变量。key为环境变量名称，value为环境变量值，均为String类型。
    **约束限制**：不涉及。
  config.runtime_env.config.{*}
    object    **参数解释**：运行环境的配置。key为配置项名称，value为配置项值。
    **约束限制**：不涉及。
  config.image
    string    -
  config.image.image_id
    string    **参数解释**：镜像ID。获取方式请参见[查看镜像列表](ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  config.image.image_version_id
    string    **参数解释**：镜像版本ID。获取方式请参见[查询镜像详情](ShowV2TenantImage.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  config.resource_config
    string    -
  config.resource_config.head_resource_spec
    string    **参数解释**：head资源配置。
    **约束限制**：仅提交作业到RayJob端点时配置。
  config.resource_config.head_resource_spec.cpu
    integer    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000。
    **默认取值**：不涉及。
  config.resource_config.head_resource_spec.memory
    integer    **参数解释**：单个head内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024。
    **默认取值**：不涉及。
  config.resource_config.head_resource_spec.gpu
    number    **参数解释**：节点的GPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  config.resource_config.head_resource_spec.npu
    number    **参数解释**：节点的NPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].cpu
    integer    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].memory
    integer    **参数解释**：内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].gpu
    number    **参数解释**：节点的GPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].npu
    number    **参数解释**：节点的NPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].worker_replicas
    integer    **参数解释**：Worker副本数量。
    **约束限制**：不涉及。
    **取值范围**：1~64。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].enable_autoscaling
    boolean    **参数解释**：是否开启worker节点的弹性伸缩。
    **约束限制**：不涉及。
    **取值范围**：可选值有：
      - true：开启弹性伸缩。取该值时worker_min_replicas和worker_max_replicas必须设置。
      - false：不开启弹性伸缩。取该值时worker_replicas必须设置。
    **默认取值**：false。
  config.resource_config.worker_resource_spec.[N].worker_min_replicas
    integer    **参数解释**：Worker最小副本数量。
    **约束限制**：不涉及。
    **取值范围**：0~64。
    **默认取值**：不涉及。
  config.resource_config.worker_resource_spec.[N].worker_max_replicas
    integer    **参数解释**：Worker最大副本数量。
    **约束限制**：不涉及。
    **取值范围**：1~64。
    **默认取值**：不涉及。
  config.rayjob_strategy
    string    -
  config.rayjob_strategy.queued_timeout
    integer    作业提交超时时间，如果超过此时间作业仍未运行，则作业失败。默认作业提交超时时间为3小时，最大值为1天，最小值为10分钟。单位：分钟。取值范围为10~1440，单位为分钟。
  config.rayjob_strategy.running_timeout
    integer    作业运行超时时间，如果超过此时间作业还未运行结束，则作业会取消运行，并标记失败。默认值为-1，表示没有配置作业运行超时时间。最小时间为10分钟，最大时间为7天。单位：分钟。取值范围为-1~10080（-1表示不配置超时），单位为分钟。
  config.rayjob_strategy.max_retry
    integer    **参数解释**：最大重试次数，用于控制作业失败后的自动重试次数。如果配置的值大于0，则自动开启失败重试；如果不配置或者配置为0，则不开启作业失败重试。
    **约束限制**：不涉及。
    **取值范围**：0~65535。
    **默认取值**：0。
  config.rayjob_strategy.retry_delay
    integer    **参数解释**：重试间隔时间，用于指定作业失败重试机制中每次重试的时间间隔，单位为秒。
    **约束限制**：不涉及。
    **取值范围**：1~3600。
    **默认取值**：30。
  config.metadata.{*}
    string    **参数解释**：用户自定义作业元数据（键值对）。
    **约束限制**：键值对数量为0~255个。key和value的值不能为空，长度不超过255个字符 。
  description
    string    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024的中文、英文字母、数字、下划线、中划线、点号、空格的组合。
    **默认取值**：不涉及。
  description
    string    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  duration
    integer    **参数解释**：运行时长，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  submission_id
    string    **参数解释**：Ray Job的唯一ID标识。
    **约束限制**：不涉及。
    **取值范围**：长度为0~64个字符。
    **默认取值**：不涉及。
  endpoint_type
    string    **参数解释**：作业对应的端点类型。
    **约束限制**：不涉及。
    **取值范围**：
      - RAY_JOB: RayJob类型的端点作业；
      - RAY_CLUSTER: RayCluster类型的端点作业；
      - RAY_FEDERATION: Ray联邦端点作业。
    **默认取值**：不涉及。
  endpoint_id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
  federation_id
    string    **参数解释**：联邦ID。
    **约束限制**：如果作业未提交到联邦端点，该字段为空字符串。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  federation_name
    string    **参数解释**：联邦名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符。
    **默认取值**：不涉及。
  create_time
    string    **参数解释**：资源创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  update_time
    string    **参数解释**：资源更新时间，使用UTC时间，ISO 8601格式，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  start_time
    string    **参数解释**：作业开始执行的时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  end_time
    string    **参数解释**：结束时间。使用UTC时间格式，格式为yyyy-MM-ddTHH:mm:ssZ，例如2023-05-30T12:24:30.401Z。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  status
    string    **参数解释**：运行状态。
    **约束限制**：不涉及。
    **取值范围**：
      - QUEUED：排队中。
      - PENDING：待处理。
      - RUNNING：运行中。
      - CANCELING：取消中。
      - CANCELED：已取消。
      - FAILED：失败。
      - QUEUED_TIMEOUT：排队超时。
      - RUNNING_TIMEOUT：运行超时。
      - SUCCEEDED：成功
    **默认取值**：不涉及。
  create_user.domain_name
    string    **参数解释**：账户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  create_user.domain_id
    string    **参数解释**：账号ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  create_user.user_name
    string    **参数解释**：用户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  create_user.user_id
    string    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  error.error_code
    string    **参数解释**：错误码。
    **取值范围**：长度为8~36个字符。
  error.error_msg
    string    **参数解释**：错误描述。
    **取值范围**：长度为2~512个字符。
  error.solution_msg
    string    **参数解释**：解决方案。
    **取值范围**：长度为0~4096个字符。
  history_server_enabled
    boolean    **参数解释**：指示该作业是否启用了历史服务器（History Server）功能。
    **约束限制**：不涉及。
    **取值范围**：
      - true：启用History Server。
      - false：禁用History Server。
    **默认取值**：false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config": {
    "entrypoint": "echo helloworldstart;\\n sleep 100;\\necho helloworldend;\\n",
    "image": {
      "image_id": "2ca95307-9e39-4ab5-a101-7c05486977b4",
      "image_version_id": "8952ce4a-86bb-4f24-95e8-f2091bfa3f49"
    },
    "rayjob_strategy": {
      "queued_timeout": 180,
      "running_timeout": 180
    },
    "resource_config": {
      "head_resource_spec": {
        "cpu": 2000,
        "gpu": 1,
        "memory": 4096,
        "npu": 1
      },
      "worker_resource_spec": [
        {
          "cpu": 2000,
          "enable_autoscaling": true,
          "gpu": 1,
          "memory": 4096,
          "npu": 1,
          "worker_max_replicas": 1,
          "worker_min_replicas": 1,
          "worker_replicas": 1
        }
      ]
    }
  },
  "create_time": "2026-06-27T10:05:24.593+00:00",
  "create_user": {
    "domain_id": "your-domain-id",
    "domain_name": "your_domain_name",
    "user_id": "your-user-id",
    "user_name": "your_user_name"
  },
  "description": "rayjob1",
  "duration": 325,
  "end_time": "2026-06-27T10:10:57.000+00:00",
  "endpoint_name": "ray-cpu-endpoint",
  "error": {
    "error_code": "AIDataLake.00000000",
    "error_msg": "Job finished successfully.",
    "solution_msg": ""
  },
  "federation_name": "ray-abc-federation",
  "history_server_enabled": false,
  "id": "019ef7e8-a783-78aa-bd98-6f56b32786c4",
  "name": "rayjob1",
  "start_time": "2026-06-27T10:05:32.000+00:00",
  "status": "SUCCEEDED",
  "update_time": "2026-06-27T10:10:57.177+00:00"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for ray job)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Ray job does not exist",
  "solution_msg": "Please check if ray job is entered correctly."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "The backend request timed out, check service health and network connectivity, then retry."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
