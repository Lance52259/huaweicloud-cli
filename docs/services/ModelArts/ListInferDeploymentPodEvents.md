# ListInferDeploymentPodEvents

本接口用于查询指定Pod的Kubernetes事件，适用于需要监控和排查Pod运行状态的场景。调用此接口前，确保已具备相应的查询权限，并提供有效的Pod ID。返回的事件列表将包含每个事件的详细信息，如事件类型、发生次数、事件名称、事件信息、发生时间等。如果提供的Pod ID无效、Pod不存在或权限不足，将返回相应的异常信息，提示用户检查输入数据的有效性和权限。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{id}}/deployments/{{deployment_name}}/instances/{{instance_name}}/pods/{{name}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_name
    required    string    path    **参数解释：**
    部署名称，在创建部署时即可在返回体中获取，也可通过查询服务部署列表获取当前用户拥有的部署，其name字段即为部署名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    required    string    path    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --instance_name
    required    string    path    **参数解释：**
    服务实例名字，可以为all，为all时去查询所有的服务实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务实例名字。
    **默认取值：**
    不涉及。
  --name
    required    string    path    **参数解释：**
    服务实例pod名字，可以为all，为all时去查询所有的服务实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务实例名字。
    **默认取值：**
    不涉及。
  --end_time
    optional    string    query    **参数解释：**
    查询结束时间，Unix时间戳（毫秒）。
    **约束限制：**
    需要与start_time同时传入或同时为空。不能早于start_time。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --start_time
    optional    string    query    **参数解释：**
    查询开始时间，Unix时间戳（毫秒）。
    **约束限制：**
    需要与end_time同时传入或同时为空。不能早于end_time。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferDeploymentPodEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeploymentPodEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "deployment_name": "value",
    "id": "value",
    "instance_name": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud ModelArts ListInferDeploymentPodEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].count
    integer    **参数解释：**
    事件发生次数。
    **取值范围：**
    不涉及。
  [N].first_timestamp
    string    **参数解释：**
    首次发生时间。
    **取值范围：**
    不涉及。
  [N].last_timestamp
    string    **参数解释：**
    最近发生时间。
    **取值范围：**
    不涉及。
  [N].message
    string    **参数解释：**
    事件信息。
    **取值范围：**
    不涉及。
  [N].reason
    string    **参数解释：**
    事件名称。
    **取值范围：**
    不涉及。
  [N].reporting_component
    string    **参数解释：**
    上报该事件的k8s组件名。
    **取值范围：**
    不涉及。
  [N].type
    string    **参数解释：**
    事件类型。
    **取值范围：**
    Normal/Warning。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "count": 5,
    "first_timestamp": "2025-05-24T08:11:24Z",
    "last_timestamp": "2025-05-24T08:11:53Z",
    "message": "Back-off restarting failed container infer-5efd9b09-1f85-49f7-8735-9ec539ebac93 in pod infer-689e24bb-4489-499b-becb-9ec539ebac93-cfvs4-role-0-68cj4gd_pool-x-infer-04f258c84780d5a52f3bc00dc15aa5e7(bc6663ae-657c-4a4b-bb3e-35011483e4e9)",
    "reason": "BackOffStart",
    "reporting_component": "kubelet",
    "type": "Warning"
  },
  {
    "count": 5,
    "first_timestamp": "2025-05-24T08:11:24Z",
    "last_timestamp": "2025-05-24T08:11:53Z",
    "message": "the failed container exited with ExitCode: 1",
    "reason": "BackOffStart",
    "reporting_component": "kubelet",
    "type": "Warning"
  },
  {
    "count": 3,
    "first_timestamp": "2025-05-24T08:11:23Z",
    "last_timestamp": "2025-05-24T08:11:38Z",
    "message": "Started container infer-5efd9b09-1f85-49f7-8735-9ec539ebac93",
    "reason": "Started",
    "reporting_component": "kubelet",
    "type": "Normal"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
