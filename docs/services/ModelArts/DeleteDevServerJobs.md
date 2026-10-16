# DeleteDevServerJobs

批量删除Lite Server Job接口用于批量移除已创建的Lite Server Job。该接口适用于以下场景：当多个Lite Server Job已完成、配置错误或需要清理资源时，用户可以通过此接口批量删除指定的Lite Server Job。使用该接口的前提条件是目标Lite Server Job已存在且用户具有管理员权限。删除操作完成后，指定的Lite Server Job将被永久移除，相关资源和配置也将被清理。若目标Lite Server Job不存在、用户无权限操作或请求参数不正确，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/dev-servers/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    optional    array<string>    body    **参数解释**：要删除的DevServer的任务id列表
```

## 请求示例

1. 执行 `hcloud ModelArts DeleteDevServerJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts DeleteDevServerJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts DeleteDevServerJobs --cli-profile=profileName --cli-jsonInput=request.json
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
