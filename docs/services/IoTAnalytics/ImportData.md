# ImportData

将数据从文件导入OBS表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/batch/jobs/import/runs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics ImportData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ImportData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bad_records_path": "string",
    "computing_resource_id": "string",
    "data_path": "string",
    "data_type": "string",
    "date_format": "string",
    "delimiter": "string",
    "escape_char": "string",
    "quote_char": "string",
    "table_id": "string",
    "timestamp_format": "string",
    "with_column_header": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics ImportData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
