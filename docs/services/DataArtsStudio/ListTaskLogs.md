# ListTaskLogs

查询实时处理集成作业日志列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration/tasks/{{task_id}}/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --task_id
    required    string    path    作业任务ID。
  --path
    optional    string    query    目录路径。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListTaskLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListTaskLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "path": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListTaskLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求是否成功。
  message
    string    返回消息。
  task_logs_content_list.[N].is_success
    boolean    请求是否成功。
  task_logs_content_list.[N].message
    string    返回消息。
  task_logs_content_list.[N].prefix
    string    日志路径前缀。
  task_logs_content_list.[N].time
    string    日志时间。
  task_logs_content_list.[N].files.[N].file_name
    string    文件名称。
  task_logs_content_list.[N].files.[N].file_type
    string    文件类型:
    - DIRECTORY：目录
    - FILE：文件
  task_logs_content_list.[N].files.[N].file_size
    integer    文件大小，单位字节。
  task_logs_content_list.[N].files.[N].display_name
    string    文件显示名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "查询日志列表成功。",
  "task_logs_content_list": [
    {
      "files": [
        {
          "display_name": "jobmanager",
          "file_name": "jobmanager",
          "file_size": 0,
          "file_type": "DIRECTORY"
        },
        {
          "display_name": "taskmanager-1-1",
          "file_name": "taskmanager-1-1",
          "file_size": 0,
          "file_type": "DIRECTORY"
        }
      ],
      "prefix": "2023-03-06_17-36-54",
      "time": "2023-03-06 17:36:54"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMR.00002",
  "error_msg": "作业不存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
