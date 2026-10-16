# ShowHistoryTransactionExportTaskInfo

DAS收集历史事务开关打开后，查询历史事务导出任务详情。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/transaction/{{instance_id}}/get-export-task-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
  --task_id
    required    integer    query    导出任务id
```

## 请求示例

```bash
hcloud DAS ShowHistoryTransactionExportTaskInfo --cli-profile=profileName --project_id=value --instance_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    导出任务id
  instance_id
    string    实例id
  task_status
    integer    任务状态
  start_time
    integer    导出任务开始时间
  end_time
    integer    导出任务结束时间
  create_at
    integer    导出任务创建时间
  export_line_num
    integer    导出记录行数
  download_url
    string    导出文件OBS下载链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1758522640172,
  "download_url": "https://obs.xx-xx-xx.myhuaweicloud.com:443/obs-test/innodbstatus_2154f176174041c68187401a968faa41in01_1758522650029.zip",
  "end_time": 1758522650338,
  "export_line_num": 204,
  "instance_id": "2154f176174041c68187401a968faa41in01",
  "start_time": 1758522650001,
  "task_id": 516,
  "task_status": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
