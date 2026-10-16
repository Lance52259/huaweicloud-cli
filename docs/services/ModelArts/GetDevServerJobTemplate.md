# GetDevServerJobTemplate

获取Lite Server Job模板详情接口用于获取指定Lite Server Job模板的详细信息。该接口适用于以下场景：当用户需要查看某个特定Job模板的详细配置，以便了解其参数设置、使用说明等信息时，可以通过此接口获取模板详情。查询操作完成后，接口将返回指定模板的详细信息，包括模板ID、名称、描述、配置参数等。若目标模板不存在，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/jobs/templates/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server任务模板id。
    **约束限制**：1 - 64字符，字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts GetDevServerJobTemplate --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：模板id。
    **取值范围**：不涉及。
  name
    string    **参数解释**：模板名称。
    **取值范围**：不涉及。
  description
    string    **参数解释**：模板描述。
    **取值范围**：不涉及。
  cmd
    string    **参数解释**：容器启动命令。
    **取值范围**：不涉及。
  swr_path
    string    **参数解释**：任务镜像。
    **取值范围**：不涉及。
  resources
    string    **参数解释**：任务规格。
    **取值范围**：不涉及。
  volumes
    string    **参数解释**：卷。
    **取值范围**：不涉及。
  volumes_mount
    string    **参数解释**：卷挂载。
    **取值范围**：不涉及。
  flavor_type
    string    **参数解释**：规格类型。
    **取值范围**：-ASCEND_SNT9B   -ASCEND_SNT9C   -ASCEND_GENERIC。
  timeout
    string    **参数解释**：任务超时时间。
    **取值范围**：不涉及。
  check_interval
    string    **参数解释**：任务的轮询周期。
    **取值范围**：不涉及。
  type
    string    **参数解释**：任务类型。
    **取值范围**：-LOG_COLLECT  -COMMON 等
  status
    string    **参数解释**：模板状态。
    **取值范围**：ACTIVE。
  params.[N].name
    string    **参数解释**：参数名称。
    **取值范围**：不涉及。
  params.[N].description
    string    **参数解释**：参数描述。
    **取值范围**：不涉及。
  params.[N].value
    string    **参数解释**：参数取值。
    **取值范围**：不涉及。
  params.[N].visible
    string    **参数解释**：是否展示在console。
    **取值范围**：- true   -false。
  params.[N].regex
    string    **参数解释**：正则校验。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_interval": "10",
  "cmd": "/root/script/start_system_config.sh",
  "flavor_type": "ASCEND_GENERIC",
  "id": "2b087a09-e90d-414c-9b15-ffec45e400e9",
  "params": [
    {
      "description": "Configure the RoCE network uplink ports properly and set up the parameter plane network with correct IP addresses, subnet masks, and gateways.",
      "name": "JOB_ITEM_RDMA_CONFIG",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "Parameter Plane Network Configuration",
      "visible": "true"
    },
    {
      "description": "Detect and fix security vulnerabilities in the HCE2.0 system.",
      "name": "JOB_ITEM_SYSTEM_FIX",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "System Bug Fixes",
      "visible": "true"
    },
    {
      "description": "Timeout of RDMA_CONFIG job item",
      "name": "TIMEOUT_RDMA_CONFIG",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "300",
      "visible": "false"
    },
    {
      "description": "Timeout of SYSTEM_FIX job item",
      "name": "TIMEOUT_SYSTEM_FIX",
      "regex": "^[A-Za-z0-9-_]{1,128}$",
      "value": "300",
      "visible": "false"
    }
  ],
  "resources": "{\"limits\":{\"cpu\":\"250m\",\"memory\":\"512Mi\"},\"requests\":{\"cpu\":\"250m\",\"memory\":\"512Mi\"}}",
  "status": "ACTIVE",
  "swr_path": "swr.cn-north-7.myhuaweicloud.com/atelier/aiserver_service_aarch64:ai_server-py_3.11-hce_2.0.2506-aarch64-20251020164959-113183f",
  "timeout": "300",
  "type": "ASCEND_SYSTEM_CONFIG",
  "volumes": "[{\"hostPath\":{\"path\":\"/tmp\"},\"name\":\"tmp\"}]",
  "volumes_mount": "[{\"mountPath\":\"/tmp\",\"name\":\"tmp\"}]"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
