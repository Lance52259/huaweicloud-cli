# ListInstances

获取任务执行结果列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --end_time
    optional    integer    query    最近运行时间查询区间的结束时间,13位时间戳(精确到毫秒)
  --limit
    optional    integer    query    每页显示的条目数量,最大值为100
  --name
    optional    string    query    规则名称
  --notify_status
    optional    string    query    通知状态 NOT_TRIGGERED:未触发,SUCCESS:成功,FAILED:失败
  --offset
    optional    integer    query    分页偏移量
  --run_status
    optional    string    query    状态, RUNNING:运行中,FAILED:失败,ALARMING:报警,SUCCESS:正常,SUSPENDING:暂停中,UNKNOWN:未定义
  --start_time
    optional    integer    query    最近运行时间查询区间的开始时间,13位时间戳(精确到毫秒)
  --task_type
    optional    string    query    任务实例类型 QUALITY_TASK:质量作业 CONSISTENCY_TASK:对账作业
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "notify_status": "value",
    "offset": 1,
    "run_status": "value",
    "start_time": 1,
    "task_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    个数
  resources.[N].id
    integer    id
  resources.[N].name
    string    名称
  resources.[N].task_id
    integer    task id
  resources.[N].task_type
    string    QUALITY_TASK:质量作业,CONSISTENCY_TASK:对账作业
  resources.[N].run_status
    string    RUNNING:运行中,FAILED:失败,ALARMING:报警,SUCCESS:正常
  resources.[N].notify_status
    string    NOT_TRIGGERED:未触发,SUCCESS:成功,FAILED:失败
  resources.[N].start_time
    integer    开始时间
  resources.[N].end_time
    integer    结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "resources": [
    {
      "end_time": 1661413381000,
      "id": 1012386207306600400,
      "name": "test-1",
      "notify_status": "NOT_TRIGGERED",
      "run_status": "SUCCESS",
      "start_time": 1661413281000,
      "task_id": 1012385458115825700,
      "task_type": "QUALITY_TASK"
    },
    {
      "end_time": 1661413380000,
      "id": 1012386190504218600,
      "name": "test-0",
      "notify_status": "NOT_TRIGGERED",
      "run_status": "SUCCESS",
      "start_time": 1661413277000,
      "task_id": 1012386182149165000,
      "task_type": "CONSISTENCY_TASK"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
