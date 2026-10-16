# ListPlaybookInstances

List playbook instances

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    ID of workspace
  --dataclass_name
    optional    string    query    Dataclass name.
  --dataobject_name
    optional    string    query    Dataobject name.
  --date_type
    optional    string    query    date type, START END
  --from_date
    optional    string    query    起始时间
  --limit
    optional    integer    query    request limit size
  --name
    optional    string    query    name
  --offset
    optional    integer    query    request offset, from 0
  --playbook_name
    optional    string    query    Playbook name.
  --status
    optional    string    query    Playbook instance status. RUNNING、FINISHED、FAILED、RETRYING、 TERMINATING、TERMINATED
  --to_date
    optional    string    query    结束时间
  --trigger_type
    optional    string    query    trigger type. DEBUG, TIMER, EVENT, MANUAL
```

## 请求示例

1. 执行 `hcloud SA ListPlaybookInstances/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ListPlaybookInstances/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_name": "value",
    "dataobject_name": "value",
    "date_type": "value",
    "from_date": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "playbook_name": "value",
    "status": "value",
    "to_date": "value",
    "trigger_type": "value"
  }
}
```

```bash
hcloud SA ListPlaybookInstances/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    tatal count
  instances
    array    list of informations of PlaybookInstanceInfo
  instances.dataclass
    string    -
  instances.dataclass.id
    string    Id value
  instances.dataclass.name
    string    Id value
  instances.dataobject
    string    -
  instances.dataobject.id
    string    Id value
  instances.dataobject.name
    string    Id value
  instances.end_time
    string    Update time
  instances.id
    string    Id value
  instances.name
    string    The name, display only
  instances.playbook
    string    -
  instances.playbook.id
    string    Id value
  instances.playbook.name
    string    Id value
  instances.playbook.version
    string    version
  instances.playbook.version_id
    string    Id value
  instances.project_id
    string    Project id value
  instances.start_time
    string    Create time
  instances.status
    string    Playbook instance status. RUNNING、FINISHED、FAILED、RETRYING、 TERMINATING、TERMINATED
  instances.trigger_type
    string    trigger type. DEBUG, TIMER, EVENT, MANUAL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 41,
  "instances": [
    {
      "dataclass": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "dataobject": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "end_time": "2021-01-30T23:00:00Z+0800",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "MyXXX",
      "playbook": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "version": "v1.1.1",
        "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
      },
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "start_time": "2021-01-30T23:00:00Z+0800",
      "status": "TERMINATED",
      "trigger_type": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
