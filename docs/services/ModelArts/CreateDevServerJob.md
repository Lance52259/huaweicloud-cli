# CreateDevServerJob

创建Lite Server任务接口用于在Lite Server上创建新的任务。该接口适用于以下场景：当用户需要在Lite Server上启动新的开发、测试或部署任务时，可以通过此接口创建并配置任务。使用该接口的前提条件是用户具有创建任务的权限，并且提供的任务配置参数符合要求。创建操作完成后，新的Lite Server任务将被成功创建，并返回任务ID和其他相关信息。若用户无权限操作、提供的参数不正确或系统资源不足，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --items.[N].type
    required    string    body    **参数解释**：细粒度任务类型。
    **取值范围**：- COMMON   - DEVICE_LOG_COLLECT 等
  --name
    required    string    body    **参数解释**：任务名称。
    **约束限制**：^[-_.a-zA-Z0-9]{1,64}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --server_ids.[N]
    required    array<string>    body    **参数解释**：DevServer实例id列表。
    **取值范围**：不涉及。
  --type
    required    string    body    **参数解释**：任务模板类型。
    **约束限制**：^[-_.a-zA-Z0-9]{1,64}$。
    **取值范围**：-COMMON  -SERVICE_DEPLOY 等。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：任务描述。
    **约束限制**：^[-_.a-zA-Z0-9]{1,64}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --is_reboot
    optional    boolean    body    **参数解释**：任务失败后是否重启。
    **约束限制**：不涉及。
    **取值范围**：- true   -false。
    **默认取值**：false。
  --items.[N].spec.{*}
    optional    string    body    **参数解释**：任务所需参数。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateDevServerJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateDevServerJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "is_reboot": true,
    "items": [
      {
        "spec": {
          "{*}": "value"
        },
        "type": "value"
      }
    ],
    "name": "value",
    "server_ids": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateDevServerJob --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_at": 1755005748201,
  "description": "任务说明",
  "id": "64e004ec-6cb0-401f-a7c0-ec2557626b16",
  "items": [
    {
      "spec": {
        "version": "24.1.rc3.10"
      },
      "type": "HDK_UPGRADE"
    }
  ],
  "name": "hdk_upgrade_task",
  "status": "FINISHED",
  "tasks": [
    {
      "cloud_server": {
        "hps_ecs_id": "e2cb187a-4c4d-495c-a5f8-3de83a4e44ce",
        "id": "39aab8e4-add9-4c2a-8fb7-c3e477e23855",
        "type": "HPS"
      },
      "create_at": 1755005748201,
      "id": "64e004ec-ad30-4038-9af1-afd321a163ad",
      "message": "the message",
      "server_id": "66d210bc-023c-490a-8664-afd321a163ad",
      "server_name": "liteserver-978c-00001",
      "status": "SUCCESS",
      "update_at": 1755005931355
    }
  ],
  "template_id": "6f02d33b-a5d6-485c-8d73-480da5870512",
  "type": "ASCEND_SOFTWARE_UPGRADE",
  "update_at": 1755005931007,
  "user_name": "modelarts_user"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
