# ExportSqlJobResult

该API用于将SQL语句的查询结果导出到OBS对象存储中，只支持导出“QUERY”类型作业的查询结果。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/jobs/{{job_id}}/export-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID
  --data_path
    required    string    body    ExportResult
  --data_type
    required    string    body    导出数据的存储格式，暂时只支持csv格式。
  --compress
    optional    string    body    导出数据的压缩格式，目前支持gzip，bzip2和deflate压缩方式； 默认值为none，表示不压缩。
  --encoding_type
    optional    string    body    导出数据的编码格式。支持"utf-8"，"gb2312"，"gbk"三种，如果不填写默认为"utf-8"。
  --escape_char
    optional    string    body    用户自定义转义字符
  --export_mode
    optional    string    body    导出模式，目前支持“ErrorIfExists”，“Overwrite”，不指定“export_mode”则默认为“ErrorIfExists”。
    
    “ErrorIfExists”：存在即报错。指定的导出目录必须不存在，如果指定目录已经存在，系统将返回错误信息，无法执行导出操作。
    “Overwrite”：覆盖。在指定目录下新建文件，会删除已有文件。
  --limit_num
    optional    integer    body    导出数据条数，默认为0表示全部
  --queue_name
    optional    string    body    指定执行该任务的队列。若不指定队列，将采用default队列执行操作。
  --quote_char
    optional    string    body    用户自定义引用字符
  --with_column_header
    optional    boolean    body    导出csv格式数据时，是否导出列名。
    
    设置为“true”，表示导出列名。
    设置为“false”，表示不导出列名。
    若为空，默认为“false”。
```

## 请求示例

1. 执行 `hcloud DLI ExportSqlJobResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ExportSqlJobResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "compress": "value",
    "data_path": "value",
    "data_type": "value",
    "encoding_type": "value",
    "escape_char": "value",
    "export_mode": "value",
    "limit_num": 1,
    "queue_name": "value",
    "quote_char": "value",
    "with_column_header": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DLI ExportSqlJobResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求发送是否成功。“true”表示请求发送成功。
  job_id
    string    此SQL将生成并提交一个新的作业，返回作业ID。用户可以使用作业ID来查询作业状态和获取作业结果。
  job_mode
    string    作业执行方式，是同步还是异步执行
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "6b29eb77-4c16-4e74-838a-2cf7959e9202",
  "job_mode": "string",
  "message": "import data to table t2 started"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
