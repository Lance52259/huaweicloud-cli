# ListInferDeploymentHpaEvents

本接口用于在已部署的服务上查看自动扩缩容策略事件，适用于查看自动扩缩容策略变动历史记录。调用此接口前，确保获取了有效的用户项目ID，服务ID，部署ID。调用成功后，会返回策略事件ID，事件状态，规则执行信息，扩缩容前实例数，扩缩容后实例数，预设目标实例数，执行记录时间。如果提供的服务ID无效、参数配置错误或系统资源不足，将返回相应的异常信息，提示用户检查输入数据的有效性或联系技术支持。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/hpa/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    **参数解释：**
    部署ID，在[添加部署](CreateInferDeployment.xml)时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其中deployment_id字段即为部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    部署ID。
    **默认取值：**
    不涉及。
  --service_id
    required    string    path    **参数解释：** 服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定每一页返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页列表的起始页，从0开始计数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --sort_dir
    optional    string    query    **参数解释：**
    排序方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ASC: 递增排序。
    - DESC: 递减排序。
    **默认取值：**
    DESC。
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，多个字段以","分隔，支持create_at, update_at，默认值update_at。
    **约束限制：**
    不涉及。
    **取值范围：**
    - lastProbeTime：按照执行记录事件排序。
    - status：按状态排序。
    **默认取值：**
    update_at。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferDeploymentHpaEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeploymentHpaEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "deployment_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ModelArts ListInferDeploymentHpaEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释：**
    当前页。
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    每一页的数量。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    自动扩缩容策略事件ID
    **取值范围：**
    事件ID
  data.[N].hpa_id
    string    **参数解释：**
    自动扩缩容策略ID
    **取值范围：**
    策略ID
  data.[N].status
    string    **参数解释：**
    自动扩缩容事件状态。
    **取值范围：**
    - SUCCESS: 成功
    - FAILED: 失败
  data.[N].message
    string    **参数解释：**
    自动扩缩容规则执行信息。
    **取值范围：**
    不涉及
  data.[N].current_replicas
    integer    **参数解释：**
    扩缩容前实例数。
    **取值范围：**
    不涉及。
  data.[N].target_replicas
    integer    **参数解释：**
    预设目标实例数。
    **取值范围：**
    不涉及。
  data.[N].final_replicas
    integer    **参数解释：**
    扩缩容后实例数。
    **取值范围：**
    不涉及。
  data.[N].record_time
    string    **参数解释：**
    执行记录时间。
    **取值范围：**
    2025-05-20 10:05:55
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "current_replicas": 1,
      "final_replicas": 2,
      "hpa_id": "1d7812a3-0032-4f7a-bf31-87849ed41577",
      "id": "58865106-c6c6-427a-9e0b-1c9e3f5bac4f",
      "message": "scale target replicas success, current replicas:1, target replicas:2, final replicas:2",
      "record_time": "2025-05-20 01:11:14",
      "status": "SUCCESS",
      "target_replicas": 2
    },
    {
      "current_replicas": 2,
      "final_replicas": 2,
      "hpa_id": "8e767bd5-ca5d-4e2f-af33-f944f15f1602",
      "id": "85b6562d-df8b-4fec-a646-a6c8fe348185",
      "message": "skip scale target replicas, current replicas:2, target replicas:2, final replicas:2",
      "record_time": "2025-05-19 01:11:14",
      "status": "SUCCESS",
      "target_replicas": 2
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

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
