# ShowBinlogExportTaskInfo

查询binlog导出任务信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/get-export-task-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --export_task_id
    required    integer    query    导出任务ID
```

## 请求示例

```bash
hcloud DAS ShowBinlogExportTaskInfo --cli-profile=profileName --project_id=value --connection_id=value --export_task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    导出任务ID
  instance_id
    string    实例ID
  task_status
    integer    任务状态。取值范围：0（初始化）、1（运行中）、2（部分成功）、3（成功）、4（失败）、-1（已删除）
  start_time
    integer    任务开始时间，单位毫秒
  end_time
    integer    任务结束时间，单位毫秒
  create_at
    integer    任务创建时间，单位毫秒
  export_line_num
    integer    导出行数
  download_url
    string    导出文件下载地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
