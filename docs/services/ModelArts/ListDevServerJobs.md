# ListDevServerJobs

查询Lite Server Job列表接口用于获取Lite Server Job的列表信息，并支持按照状态、ID等相关字段进行过滤。该接口适用于以下场景：当用户需要查看多个Lite Server Job的概要信息，例如在监控作业状态、排查问题或进行日常管理时，可以通过此接口获取符合过滤条件的Job列表。使用该接口的前提条件是用户具有查看权限。查询操作完成后，接口将返回符合条件的Lite Server Job列表，包括每个Job的ID、状态、创建时间等基本信息。若用户无权限操作或请求参数不正确，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释**：Lite Server job id。
    **约束限制**：无。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：Lite Server job的name。
    **约束限制**：无。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：Lite Server job的状态。
    **约束限制**：无。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：Lite Server job的类型。
    **约束限制**：无。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --visible
    optional    boolean    query    **参数解释**：是否可见。
    **约束限制**：bool。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListDevServerJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListDevServerJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "name": "value",
    "status": "value",
    "type": "value",
    "visible": true
  }
}
```

```bash
hcloud ModelArts ListDevServerJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：任务id。
    **取值范围**：不涉及。
  data.[N].name
    string    **参数解释**：任务名称。
    **取值范围**：不涉及。
  data.[N].user_name
    string    **参数解释**：用户名。
    **取值范围**：不涉及。
  data.[N].description
    string    **参数解释**：任务描述。
    **取值范围**：不涉及。
  data.[N].type
    string    **参数解释**：任务类型。
    **取值范围**：- COMMON  -SERVICE_DEPLOY  等。
  data.[N].status
    string    **参数解释**：任务状态。
    **取值范围**：- PROCESSING,  -FINISHED,  -DELETED。
  data.[N].abnormal_count
    integer    **参数解释**：task失败的节点数量。
    **取值范围**：不涉及。
  data.[N].create_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  data.[N].update_at
    string    **参数解释**：更新时间。
    **取值范围**：不涉及。
  pages
    integer    **参数解释**：总页数。
    **取值范围**：不涉及。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "abnormal_count": 0,
      "create_at": 1749536420547,
      "id": "03af7361-5cba-44d4-b29b-4dcc5d9dff51",
      "name": "software-upgrade-792a",
      "status": "FINISHED",
      "type": "ASCEND_SOFTWARE_UPGRADE",
      "update_at": 1749536603947,
      "user_name": "modelarts_user"
    },
    {
      "abnormal_count": 0,
      "create_at": 1749523685137,
      "description": "POC",
      "id": "62c89f77-fc81-45a8-9647-d6e457e73954",
      "name": "diagnosis-81ef",
      "status": "FINISHED",
      "type": "ASCEND_DIAGNOSIS",
      "update_at": 1749523899848,
      "user_name": "modelarts_user"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
