# ShowExportTaskInfo

查看全量SQL导出任务详情

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/get-export-task-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    number    query    任务ID
```

## 请求示例

```bash
hcloud DAS ShowExportTaskInfo --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_at
    integer    创建时间
  download_url
    string    下载链接
  end_time
    integer    结束时间
  export_line_num
    integer    导出条数
  instance_id
    string    实例ID
  last_record_time
    integer    最新SQL执行时间
  start_time
    integer    开始时间
  task_id
    integer    任务ID
  task_status
    integer    任务状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1785306736644,
  "download_url": "https://obs.cn-north-7.ulanqab.huawei.com:443/fullsql_bcfa9xxx.zip",
  "end_time": 1785306740707,
  "export_line_num": 15,
  "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
  "last_record_time": 1785306537246,
  "start_time": 1785306740004,
  "task_id": 12,
  "task_status": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
