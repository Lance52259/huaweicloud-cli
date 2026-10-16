# ListPlaybookInstances

查询剧本实例列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    required    integer    query    分页查询参数，用于指定一次查询最多的结果数，从1开始，limit 和 offset相加需要小于10000
  --offset
    required    integer    query    分页查询参数。用于指定查询结果的起始位置，从0开始, limit 和 offset相加需要小于10000
  --dataclass_name
    optional    string    query    数据类名称
  --dataobject_name
    optional    string    query    数据对象名称
  --date_type
    optional    string    query    时间类型. START--按照开始时间检索, END--按照结束时间检索
  --from_date
    optional    string    query    查询起始时间，时间格式 yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z
  --name
    optional    string    query    实例名称
  --playbook_name
    optional    string    query    剧本名称
  --status
    optional    string    query    剧本实例状态. (RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  --to_date
    optional    string    query    查询结束时间，时间格式 yyyy-MM-dd'T'HH:mm:ss.SSS'Z'Z
  --trigger_type
    optional    string    query    触发类型. TIMER--定时触发, EVENT--事件触发
```

## 请求示例

1. 执行 `hcloud SecMaster ListPlaybookInstances/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPlaybookInstances/v1 --skeleton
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
hcloud SecMaster ListPlaybookInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  instances.[N].id
    string    剧本实例ID
  instances.[N].name
    string    剧本实例名称
  instances.[N].project_id
    string    项目ID
  instances.[N].playbook.id
    string    剧本ID
  instances.[N].playbook.version_id
    string    剧本版本ID
  instances.[N].playbook.name
    string    名称
  instances.[N].playbook.version
    string    版本
  instances.[N].dataclass.id
    string    数据类ID
  instances.[N].dataclass.name
    string    数据类名称
  instances.[N].dataobject.id
    string    唯一标识ID
  instances.[N].dataobject.name
    string    名称
  instances.[N].status
    string    剧本实例状态. (RUNNING--运行中、FINISHED--成功、FAILED--失败、RETRYING--重试中、TERMINATING--终止中、TERMINATED--已终止)
  instances.[N].trigger_type
    string    触发类型. TIMER--定时触发, EVENT--事件触发
  instances.[N].start_time
    string    创建时间
  instances.[N].end_time
    string    更新时间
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
  ]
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
