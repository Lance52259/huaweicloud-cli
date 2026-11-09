# ImportTable

该API用于将数据从文件导入DLI或OBS表，目前仅支持将OBS上的数据导入DLI或OBS中。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/jobs/import-table`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_path
    required    string    body    导入的数据路径（当前仅支持导入OBS上的数据，且OBS路径须以s3a开头）。
  --data_type
    required    string    body    导入的数据类型（当前支持csv、parquet、orc、json、avro数据类型）。
  --database_name
    required    string    body    导入表所属的数据库名称。
  --table_name
    required    string    body    导入表的名称。
  --bad_records_path
    optional    string    body    作业执行过程中的bad records存储目录。设置该配置项后，bad records不会导入到目标表。
  --conf.[N]
    optional    array<string>    body    用于定义此配置项的参数
  --date_format
    optional    string    body    指定特定的日期格式，默认为“yyyy-MM-dd”。日期格式字符定义详见表3。导入CSV及JSON类型数据时可指定。
  --delimiter
    optional    string    body    用户自定义数据分隔符，默认为逗号。导入CSV类型数据时可指定。
  --escape_char
    optional    string    body    用户自定义转义字符，默认为反斜杠。导入CSV类型数据时可指定。
  --overwrite
    optional    boolean    body    是否覆盖之前的数据
  --partition_spec.{*}
    optional    object    body    表示需要导入到哪个分区
  --queue_name
    optional    string    body    指定执行该任务的队列。若不指定队列，将采用default队列执行操作。
  --quote_char
    optional    string    body    用户自定义引用字符，默认为双引号。导入CSV类型数据时可指定。
  --timestamp_format
    optional    string    body    指定特定的时间格式，默认为“yyyy-MM-dd HH:mm:ss”。时间格式字符定义详见表3。导入CSV及JSON类型数据时可指定。
  --with_column_header
    optional    boolean    body    导入数据中的第一行数据是否包括列名，即表头。默认为“false”，表示不包括列名。导入CSV类型数据时可指定。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ImportTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ImportTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bad_records_path": "string",
    "conf": [
      {}
    ],
    "data_path": "s3a://home/data1/DLI/t1.csv",
    "data_type": "csv",
    "database_name": "db2",
    "date_format": "dd-yyyy-MM",
    "delimiter": ",",
    "escape_char": ",",
    "overwrite": true,
    "partition_spec": {
      "{*}": "value"
    },
    "queue_name": "queue2",
    "quote_char": ",",
    "table_name": "t2",
    "timestamp_format": "yyyy-MM-dd'T'HH:mm:ss.SSSZZ",
    "with_column_header": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ImportTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
