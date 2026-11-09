# RunRayJob

运行Ray作业。本接口为异步接口，当前运行作业请求下发成功后会返回job_id，此时运行作业并没有立即完成，需要通过调用[查看Ray作业详情](ShowRayJob.xml)查询Job状态，当Job状态为SUCCEEDED时代表运行作业成功。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/ray-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Client-Token
    optional    string    header    **参数解释**：幂等性校验唯一标识，非必填。1小时内携带相同token的请求，将视为重复请求，返回上一次成功的响应结果。
    **约束限制**：长度0-128。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --config
    required    string    body    **参数解释**：Ray作业类型的配置信息。key为配置项名称，value为配置项值。
    **约束限制**：不涉及。
  --config.entrypoint
    required    string    body    **参数解释**：运行作业主脚本。
    **约束限制**：不涉及。
    **取值范围**：长度为1~102400个字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：端点名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符。包含小写字母、数字、中划线的组合。字母开头、字母或数字结尾。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：Job名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的英文字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：Job名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的英文字母、数字、中划线。
    **默认取值**：不涉及。
  --config.image
    optional    string    body    -
  --config.image.image_id
    optional    string    body    **参数解释**：镜像ID。获取方式请参见[查看镜像列表](ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --config.image.image_version_id
    optional    string    body    **参数解释**：镜像版本ID。获取方式请参见[查询镜像详情](ShowV2TenantImage.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --config.job_config
    optional    string    body    -
  --config.job_config.raycluster_endpoint_name.[N]
    optional    array<string>    body    **参数解释**：作业将运行的Ray集群端点列表，可设置多个。
    **约束限制**：不涉及。
    **取值范围**：每个元素最小长度1，最大长度63。
    **默认取值**：不涉及。
  --config.job_config.task_resources.[N]
    optional    array<string>    body    **参数解释**：资源类型可以包括：NPU、CPU、GPU、MEM。
    **约束限制**：不涉及。
    **取值范围**：最小长度3，最大长度3。
    **默认取值**：不涉及。
  --config.metadata.{*}
    optional    string    body    **参数解释**：用户自定义作业元数据（键值对）。
    **约束限制**：键值对数量为0~255个。key和value的值不能为空，长度不超过255个字符 。
  --config.rayjob_strategy
    optional    string    body    -
  --config.rayjob_strategy.max_retry
    optional    integer    body    **参数解释**：最大重试次数，用于控制作业失败后的自动重试次数。如果配置的值大于0，则自动开启失败重试；如果不配置或者配置为0，则不开启作业失败重试。
    **约束限制**：不涉及。
    **取值范围**：0~65535。
    **默认取值**：0。
  --config.rayjob_strategy.queued_timeout
    optional    integer    body    作业提交超时时间，如果超过此时间作业仍未运行，则作业失败。默认作业提交超时时间为3小时，最大值为1天，最小值为10分钟。单位：分钟。取值范围为10~1440，单位为分钟。
  --config.rayjob_strategy.retry_delay
    optional    integer    body    **参数解释**：重试间隔时间，用于指定作业失败重试机制中每次重试的时间间隔，单位为秒。
    **约束限制**：不涉及。
    **取值范围**：1~3600。
    **默认取值**：30。
  --config.rayjob_strategy.running_timeout
    optional    integer    body    作业运行超时时间，如果超过此时间作业还未运行结束，则作业会取消运行，并标记失败。默认值为-1，表示没有配置作业运行超时时间。最小时间为10分钟，最大时间为7天。单位：分钟。取值范围为-1~10080（-1表示不配置超时），单位为分钟。
  --config.resource_config
    optional    string    body    -
  --config.resource_config.head_resource_spec
    optional    string    body    **参数解释**：head资源配置。
    **约束限制**：仅提交作业到RayJob端点时配置。
  --config.resource_config.head_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000。
    **默认取值**：不涉及。
  --config.resource_config.head_resource_spec.gpu
    optional    number    body    **参数解释**：节点的GPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  --config.resource_config.head_resource_spec.memory
    optional    integer    body    **参数解释**：单个head内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024。
    **默认取值**：不涉及。
  --config.resource_config.head_resource_spec.npu
    optional    number    body    **参数解释**：节点的NPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].cpu
    optional    integer    body    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：最小值为1000。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].enable_autoscaling
    optional    boolean    body    **参数解释**：是否开启worker节点的弹性伸缩。
    **约束限制**：不涉及。
    **取值范围**：可选值有：
      - true：开启弹性伸缩。取该值时worker_min_replicas和worker_max_replicas必须设置。
      - false：不开启弹性伸缩。取该值时worker_replicas必须设置。
    **默认取值**：false。
  --config.resource_config.worker_resource_spec.[N].gpu
    optional    number    body    **参数解释**：节点的GPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].memory
    optional    integer    body    **参数解释**：内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：最小值为1024。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].npu
    optional    number    body    **参数解释**：节点的NPU数量。
    **约束限制**：不支持小于1的值或带小数部分的值（如0.5, 1.5）。
    **取值范围**：需配置为大于等于1.0，且必须为整数值（如1.0, 2.0, 3.0, ...）。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].worker_max_replicas
    optional    integer    body    **参数解释**：Worker最大副本数量。
    **约束限制**：不涉及。
    **取值范围**：1~64。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].worker_min_replicas
    optional    integer    body    **参数解释**：Worker最小副本数量。
    **约束限制**：不涉及。
    **取值范围**：0~64。
    **默认取值**：不涉及。
  --config.resource_config.worker_resource_spec.[N].worker_replicas
    optional    integer    body    **参数解释**：Worker副本数量。
    **约束限制**：不涉及。
    **取值范围**：1~64。
    **默认取值**：不涉及。
  --config.runtime_env
    optional    string    body    -
  --config.runtime_env.config.{*}
    optional    object    body    **参数解释**：运行环境的配置。key为配置项名称，value为配置项值。
    **约束限制**：不涉及。
  --config.runtime_env.env_vars.{*}
    optional    string    body    **参数解释**：要设置的环境变量。key为环境变量名称，value为环境变量值，均为String类型。
    **约束限制**：不涉及。
  --config.runtime_env.pip.[N]
    optional    array<string>    body    **参数解释**：pip软件包项。
    **约束限制**：不涉及。
    **取值范围**：最小长度1，最大长度127。
    **默认取值**：不涉及。
  --config.runtime_env.working_dir
    optional    string    body    **参数解释**：代码将在其中运行的工作目录。
    **约束限制**：必须是远程URI，如OBS路径。
    **取值范围**：最小长度1，最大长度2048。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0~1024的中文、英文字母、数字、下划线、中划线、点号、空格的组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake RunRayJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake RunRayJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config": {
      "entrypoint": "string",
      "image": {
        "image_id": "string",
        "image_version_id": "string"
      },
      "job_config": {
        "raycluster_endpoint_name": [
          {}
        ],
        "task_resources": [
          {}
        ]
      },
      "metadata": {
        "{*}": "value"
      },
      "rayjob_strategy": {
        "max_retry": 0,
        "queued_timeout": 0,
        "retry_delay": 0,
        "running_timeout": 0
      },
      "resource_config": {
        "head_resource_spec": {
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        },
        "worker_resource_spec": [
          {
            "cpu": 0,
            "enable_autoscaling": true,
            "gpu": 0,
            "memory": 0,
            "npu": 0,
            "worker_max_replicas": 0,
            "worker_min_replicas": 0,
            "worker_replicas": 0
          }
        ]
      },
      "runtime_env": {
        "config": {
          "{*}": "value"
        },
        "env_vars": {
          "{*}": "value"
        },
        "pip": [
          {}
        ],
        "working_dir": "string"
      }
    },
    "description": {},
    "endpoint_name": "string",
    "name": {}
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake RunRayJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**：作业ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e"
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
  "error_code": "AIDataLake.01042001",
  "error_msg": "Endpoint not exists in workspace.",
  "solution_msg": "Please check if endpoint or workspace is correct."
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
