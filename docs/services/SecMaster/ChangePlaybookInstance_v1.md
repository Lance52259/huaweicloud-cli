# ChangePlaybookInstance

操作剧本实例

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances/{{instance_id}}/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    剧本实例ID
  --workspace_id
    required    string    path    工作空间ID
  --operation
    optional    string    body    操作类型。重试： RETRY 终止： TERMINATE
```

## 请求示例

```bash
hcloud SecMaster ChangePlaybookInstance/v1 --cli-profile=profileName --project_id=value --instance_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    剧本实例ID
  name
    string    剧本实例名称
  project_id
    string    项目ID
  playbook.id
    string    剧本ID
  playbook.version_id
    string    剧本版本ID
  playbook.name
    string    名称
  playbook.version
    string    版本
  dataclass.id
    string    数据类ID
  dataclass.name
    string    数据类名称
  dataobject.id
    string    唯一标识ID
  dataobject.name
    string    名称
  status
    string    剧本实例状态. (RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  trigger_type
    string    触发类型. TIMER--定时触发, EVENT--事件触发
  start_time
    string    创建时间
  end_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dataclass": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "数据类名称"
  },
  "dataobject": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "数据对象名称"
  },
  "end_time": "2021-01-30T23:00:00Z+0800",
  "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "name": "name",
  "playbook": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "剧本名称",
    "version": "v1.1.1",
    "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "start_time": "2021-01-30T23:00:00Z+0800",
  "status": "TERMINATED",
  "trigger_type": "EVENT"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
