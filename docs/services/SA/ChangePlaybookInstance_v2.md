# ChangePlaybookInstance

Operation Playbook Instance.

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instance _id
  --workspace_id
    required    string    path    ID of workspace
  --operation
    optional    string    body    重试： RETRY  终止： TERMINATE
```

## 请求示例

```bash
hcloud SA ChangePlaybookInstance/v2 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dataclass
    string    -
  dataclass.id
    string    Id value
  dataclass.name
    string    Id value
  dataobject
    string    -
  dataobject.id
    string    Id value
  dataobject.name
    string    Id value
  end_time
    string    Update time
  id
    string    Id value
  name
    string    The name, display only
  playbook
    string    -
  playbook.id
    string    Id value
  playbook.name
    string    Id value
  playbook.version
    string    version
  playbook.version_id
    string    Id value
  project_id
    string    Project id value
  start_time
    string    Create time
  status
    string    Playbook instance status. RUNNING、FINISHED、FAILED、RETRYING、 TERMINATING、TERMINATED
  trigger_type
    string    trigger type. DEBUG, TIMER, EVENT, MANUAL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
