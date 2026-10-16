# ListTaskExecuteDetail

查询定时任务执行子任务列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schedule-task/{{execute_history_id}}/execute-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execute_history_id
    required    string    path    定时任务唯一标识。
  --limit
    optional    integer    query    查询的数量，值区间[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
```

## 请求示例

```bash
hcloud WorkspaceApp ListTaskExecuteDetail --cli-profile=profileName --project_id=value --execute_history_id=value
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
  items.[N].execute_id
    string    主任务记录id。
  items.[N].server_id
    string    操作的server_id。
  items.[N].server_name
    string    操作的机器名称。
  items.[N].status
    string    job状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 完成
    * `FAILED` - 失败
  items.[N].task_type
    string    定时任务类型：
    * `RESTART_SERVER` - 定时重启服务器
    * `START_SERVER` - 定时开机
    * `STOP_SERVER` - 定时关机
    * `REINSTALL_OS` - 定时重装操作系统
  items.[N].time_zone
    string    时区。
  items.[N].begin_time
    string    子任务开始时间。
  items.[N].end_time
    string    子任务结束时间。
  items.[N].result_code
    string    任务执行失败时的错误码。
  items.[N].result_message
    string    任务失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "begin_time": "2022-03-07T10:40:43.858Z",
      "end_time": "2022-03-07T10:40:43.858Z",
      "execute_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "result_code": "WKS.00129901",
      "result_message": "The service is now unavailable to process the request.",
      "server_id": "62f48b59-0ebb-4b1e-ad35-f64948a0591b",
      "server_name": "APS-WKSAPP1",
      "status": "WAITING",
      "task_type": "RESTART_SERVER",
      "time_zone": "Asia/Shanghai"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
