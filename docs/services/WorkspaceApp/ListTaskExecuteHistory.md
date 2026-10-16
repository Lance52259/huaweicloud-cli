# ListTaskExecuteHistory

查询定时任务执行列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedule-task/{{task_id}}/execute-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    定时任务唯一标识。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

```bash
hcloud WorkspaceApp ListTaskExecuteHistory --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    定时任务执行记录主键id。
  items.[N].task_id
    string    定时任务主键id。
  items.[N].task_type
    string    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  items.[N].status
    string    job状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 完成
    * `FAILED` - 失败
  items.[N].scheduled_type
    string    执行周期：
    * `FIXED_TIME` - 指定时间
    * `DAY` - 按天
    * `WEEK` - 按周
    * `MONTH` - 按月
  items.[N].total_count
    integer    总子任务数。
  items.[N].success_count
    integer    成功的子任务数。
  items.[N].failed_count
    integer    失败的子任务数。
  items.[N].excuting_count
    integer    正在执行的子任务数。
  items.[N].time_zone
    string    时区。
  items.[N].begin_time
    string    任务开始时间。
  items.[N].end_time
    string    任务结束时间。
  items.[N].create_time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "create_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "excuting_count": 4,
      "failed_count": 4,
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "scheduled_type": "day",
      "status": "WAITING",
      "success_count": 5,
      "task_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai",
      "total_count": 10
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
