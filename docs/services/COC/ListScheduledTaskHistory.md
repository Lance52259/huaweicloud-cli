# ListScheduledTaskHistory

查询定时运维历史记录列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/schedule/task/history`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    每页数量
  --task_id
    required    string    query    ID of ScheduledTask
  --finished_end_time
    optional    integer    query    结束时间参数的查询结束区间时间戳
  --finished_start_time
    optional    integer    query    结束时间参数的查询开始区间时间戳
  --id
    optional    string    query    工单ID
  --marker
    optional    string    query    上一页数据的最后一条记录的id
  --offset
    optional    integer    query    分页指针
  --region
    optional    string    query    区域
  --sort_dir
    optional    string    query    排序方式，asc升序，desc降序
  --sort_key
    optional    string    query    排序字段名：支持 started_time,finished_time
  --started_end_time
    optional    integer    query    开始时间参数的查询结束区间时间戳
  --started_start_time
    optional    integer    query    开始时间参数的查询开始区间时间戳
  --status
    optional    string    query    状态
```

## 请求示例

1. 执行 `hcloud COC ListScheduledTaskHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScheduledTaskHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "finished_end_time": 1,
    "finished_start_time": 1,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "region": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "started_end_time": 1,
    "started_start_time": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud COC ListScheduledTaskHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    定时运维历史记录总数量
  next_maker
    string    分页标记
  scheduled_task_history_list.[N].id
    string    历史记录ID
  scheduled_task_history_list.[N].task_type
    string    引用任务类型
  scheduled_task_history_list.[N].execution_id
    string    执行ID
  scheduled_task_history_list.[N].associated_task_name
    string    引用任务名称
  scheduled_task_history_list.[N].associated_task_name_en
    string    引用任务名称(英文)
  scheduled_task_history_list.[N].region
    string    区域
  scheduled_task_history_list.[N].created_by
    string    创建人
  scheduled_task_history_list.[N].started_time
    integer    开始时间时间戳
  scheduled_task_history_list.[N].finished_time
    integer    结束时间时间戳
  scheduled_task_history_list.[N].status
    string    状态
  scheduled_task_history_list.[N].execution_msg
    string    执行结果描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next_maker": "string",
  "scheduled_task_history_list": [
    {
      "associated_task_name": "string",
      "associated_task_name_en": "string",
      "created_by": "string",
      "execution_id": "string",
      "execution_msg": "string",
      "finished_time": 0,
      "id": "string",
      "region": "string",
      "started_time": 0,
      "status": "string",
      "task_type": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
