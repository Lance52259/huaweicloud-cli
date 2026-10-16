# GetDevServerJobService

根据服务id获取Lite Server部署服务详情。该接口适用于以下场景：当用户需要查看部署服务详情，以便查看已部署服务的状态、api等信息时，可以通过此接口获取服务详情。使用该接口的前提条件是用户具有查看服务的权限。查询操作完成后，接口将返回此部署服务的详细信息，包括名称、状态、描述、所用模型、实例详情等信息。若用户无权限操作或无相应id，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/jobs/services/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：部署服务的id。
    **约束限制**：字母、数字和中划线。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts GetDevServerJobService --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：部署服务的id。
    **取值范围**：不涉及。
  name
    string    **参数解释**：部署服务名称。
    **取值范围**：不涉及。
  status
    string    **参数解释**：部署实例状态。
    **取值范围**：- CREATING  - RUNNING  - FAILED  -DELETED  - ERROR。
  spec.{*}
    string    **参数解释**：部署服务特性参数。
    **取值范围**：不涉及。
  instances.[N].id
    string    **参数解释**：部署实例id。
    **取值范围**：不涉及。
  instances.[N].status
    string    **参数解释**：部署实例状态。
    **取值范围**：- CREATING - RUNNING  - FAILED  -DELETED - ERROR
  instances.[N].endpoints
    string    **参数解释**：调用方式信息。
    **取值范围**：不涉及。
  model.name
    string    **参数解释**：模型名称。
    **取值范围**：不涉及。
  model.url
    string    **参数解释**：模型OBS路径。
    **取值范围**：不涉及。
  model.quant_type
    string    **参数解释**：量化数据类型。
    **取值范围**：- w8A8 - fp16
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "da126646-035a-4c74-a4ff-5ef77bbb2881",
  "instances": [
    {
      "endpoints": "api:http://192.168.0.37:8080/v1/chat/completions,open_web_ui:http://192.168.0.37:30000",
      "id": "da126646-0576-4a7d-8957-462bb8687e10",
      "status": "CREATING"
    }
  ],
  "model": {
    "name": "DeepSeek-R1",
    "quant_type": "w8a8",
    "url": "https://models-jl.obs.cn-north-7.ulanqab.huawei.com/DeepSeek-R1-w8a8-vllm-fusion"
  },
  "name": "k8s_SERVICE_DEPLOY",
  "spec": {
    "deploy_openwebui": "false",
    "instance_num": "1",
    "model_name": "DeepSeek-V3",
    "mount_path": "/mnt/aiserver/model",
    "sfs_turbo_id": ""
  },
  "status": "CREATING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
