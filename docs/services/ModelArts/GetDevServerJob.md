# GetDevServerJob

查询Lite Server Job详情接口用于获取指定Lite Server Job的详细信息。该接口适用于以下场景：当用户需要查看某个Lite Server Job的执行状态、配置参数、日志信息等详细数据时，可以通过此接口获取相关信息。使用该接口的前提条件是目标Lite Server Job已存在且用户具有查看权限。查询操作完成后，接口将返回指定Lite Server Job的详细信息，包括但不限于Job ID、状态、创建时间、执行时间、配置参数和日志等。若目标Lite Server Job不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/jobs/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server job id。
    **约束限制**：必填。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts GetDevServerJob --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  update_at
    string    **参数解释**：更新时间。
    **取值范围**：不涉及。
  id
    string    **参数解释**：任务ID。
    **取值范围**：不涉及。
  name
    string    **参数解释**：任务名称。
    **取值范围**：不涉及。
  type
    string    **参数解释**：任务模板类型。
    **取值范围**：- COMMON  -SERVICE_DEPLOY 等。
  status
    string    **参数解释**：状态。
    **取值范围**：- ACTIVE。
  items.[N].type
    string    **参数解释**：细粒度任务类型。
    **取值范围**：- COMMON   - DEVICE_LOG_COLLECT 等
  items.[N].spec.{*}
    string    **参数解释**：任务所需参数。
  tasks.[N].id
    string    **参数解释**：task的ID。
    **取值范围**：不涉及。
  tasks.[N].server_id
    string    **参数解释**：devserver机器ID。
    **取值范围**：不涉及。
  tasks.[N].server_name
    string    **参数解释**：devserver机器名称。
    **取值范围**：不涉及。
  tasks.[N].status
    string    **参数解释**：task状态。
    **取值范围**：- PROCESSING  -SUCCESS  - FAILED  - SKIPPED
  tasks.[N].cloud_server.{*}
    string    **参数解释**：底层ECS/BMS/HPS ID。
  tasks.[N].message
    string    **参数解释**：输出信息。
    **取值范围**：不涉及。
  tasks.[N].create_at
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  tasks.[N].update_at
    string    **参数解释**：更新时间。
    **取值范围**：不涉及。
  template_id
    string    **参数解释**：任务模板ID。
    **取值范围**：不涉及。
  user_name
    string    **参数解释**：下发任务的用户信息。
    **取值范围**：不涉及。
  abnormal_count
    integer    **参数解释**：task失败的节点数量。
    **取值范围**：不涉及。
  description
    string    **参数解释**：描述。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_count": 0,
  "create_at": 1757558550702,
  "description": "昇腾软件查询",
  "id": "0319470a-7fad-452e-bff0-d3ba3bd83955",
  "items": [
    {
      "type": "HDK_QUERY"
    }
  ],
  "name": "software-query",
  "status": "FINISHED",
  "tasks": [
    {
      "cloud_server": {
        "id": "0c12a47a-0103-4fdb-bf85-7a09a8f53ac9",
        "type": "BMS"
      },
      "create_at": 1757558550733,
      "id": "0319470a-2524-4b1e-bb91-09e776701d78",
      "message": "Driver: 24.1.0.3 | Firmware: 7.5.0.5.220",
      "server_id": "3384bdb0-2d31-4fe9-946e-09e776701d78",
      "server_name": "liteserver-a2-aiserver-test",
      "status": "SUCCESS",
      "update_at": 1757558564470
    }
  ],
  "template_id": "2b087a09-e90d-414c-9b15-ffec45e400e7",
  "type": "ASCEND_SOFTWARE_QUERY",
  "update_at": 1757558564458,
  "user_name": "modelarts_user"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
