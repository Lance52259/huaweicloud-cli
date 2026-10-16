# ImportData

将数据从文件导入OBS表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/batch/jobs/import/runs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computing_resource_id
    required    string    body    计算资源ID。
  --data_path
    required    string    body    导入的数据路径（当前仅支持导入OBS上的数据，且OBS路径须以s3a开头）。必须先把该OBS桶添加到离线数据源。
  --data_type
    required    string    body    导入的数据类型（当前支持csv、parquet、orc、json、avro数据类型）。
  --table_id
    required    string    body    表ID。
  --bad_records_path
    optional    string    body    作业执行过程中的bad records存储目录。设置该配置项后，bad records不会导入到目标表。
  --date_format
    optional    string    body    指定特定的日期格式，默认为“yyyy-MM-dd”。日期格式字符定义详见表3。导入CSV及JSON类型数据时可指定。
  --delimiter
    optional    string    body    用户自定义数据分隔符，默认为逗号。导入CSV类型数据时可指定。
  --escape_char
    optional    string    body    用户自定义转义字符，默认为反斜杠。导入CSV类型数据时可指定。
  --quote_char
    optional    string    body    用户自定义引用字符，默认为双引号。导入CSV类型数据时可指定。
  --timestamp_format
    optional    string    body    指定特定的时间格式，默认为“yyyy-MM-dd HH:mm:ss”。时间格式字符定义详见表3。导入CSV及JSON类型数据时可指定。
  --with_column_header
    optional    string    body    导入数据中的第一行数据是否包括列名，即表头。默认为“false”，表示不包括列名。导入CSV类型数据时可指定。
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ImportData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ImportData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bad_records_path": "value",
    "computing_resource_id": "value",
    "data_path": "value",
    "data_type": "value",
    "date_format": "value",
    "delimiter": "value",
    "escape_char": "value",
    "quote_char": "value",
    "table_id": "value",
    "timestamp_format": "value",
    "with_column_header": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics ImportData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_id
    string    表ID。
  job_id
    string    作业ID。
  run_id
    string    作业运行ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string",
  "run_id": "string",
  "table_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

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
