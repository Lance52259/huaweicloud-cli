# ListScheduleRecordTasks

查询指定时间范围内启动和结束的计划录制任务列表。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedule/record/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    查询任务结束时间，Unix 时间戳。EndTime 必须大于 StartTime，设置时间不早于当前时间之前90天的时间，且查询时间跨度不超过一周。（任务开始结束时间必须在查询时间范围内）。
  --app
    optional    string    query    应用名称，在domain有值的情况下生效
  --domain
    optional    string    query    推流域名
  --limit
    optional    integer    query    分页场景下的每页记录数，取值范围[1,100]，缺省值10
  --offset
    optional    integer    query    分页场景下的偏移量，表示从此偏移量开始查询，offset大于等于0，缺省值为0，需要每次查询增加limit的值才能查询全部数据
  --start_time
    optional    integer    query    查询任务开始时间，Unix 时间戳。设置时间不早于当前时间之前90天的时间，且查询时间跨度不超过一周。
  --stream
    optional    string    query    流名称，在domain和app有值的情况下生效
  --task_id
    optional    string    query    录制任务ID
```

## 请求示例

1. 执行 `hcloud Live ListScheduleRecordTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListScheduleRecordTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "domain": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "stream": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Live ListScheduleRecordTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果的总元素数量
  offset
    integer    记录偏移量
  limit
    integer    当前页条目数
  tasks.[N].domain
    string    推流域名
  tasks.[N].app
    string    应用名称
  tasks.[N].stream
    string    流名称
  tasks.[N].start_time
    integer    录制任务开始时间，Unix时间戳。如果不填表示立即启动录制。EndTime - StartTime不能超过24小时。
  tasks.[N].end_time
    integer    录制任务结束时间，Unix时间戳。设置时间必须大于StartTime及当前时间，且小于当前时间+7天。
  tasks.[N].template_id
    string    录制模板ID，对应模板必须存在否则会启动失败。
  tasks.[N].stop_time
    integer    任务停止时间，当前还在生效的任务此值为0，任务未被停止但是超过了end_time后此值为自动停止时间。
  tasks.[N].task_id
    string    录制任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "tasks": [
    {
      "app": "live",
      "domain": "publish.domain.com",
      "end_time": 1733025600,
      "start_time": 1733018400,
      "stop_time": 1733025600,
      "stream": "huawei",
      "task_id": "4af897a3-e4d7-6fe5-a2c5-7ef48f24e581",
      "template_id": "3af897a4-e4d7-6fe5-a2c5-7ef48f24e58a"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
