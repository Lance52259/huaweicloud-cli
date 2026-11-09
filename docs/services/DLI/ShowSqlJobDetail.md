# ShowSqlJobDetail

该API用于查询作业的详细信息，如作业的databasename、tablename、file size和export mode等信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/jobs/{{job_id}}/detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud DLI ShowSqlJobDetail --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  compress
    string    导出作业时，用户指定的压缩方式。
  data_path
    string    导入或导出的文件路径。
  data_type
    string    导入或导出的数据类型（当前仅支持csv）。
  database_name
    string    记录其操作的表所在的数据库名称。类型为Import和Export作业才有“database_name”属性。
  date_format
    string    导入作业时，指定表的日期格式。
  delimiter
    string    导入作业时，用户自定义数据分隔符。
  duration
    integer    作业运行时长，单位毫秒。
  escape_char
    string    导入作业时，用户自定义转义字符。
  export_mode
    string    导出数据或保存查询结果时，指定的导出模式。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  job_id
    string    作业ID。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  owner
    string    提交作业的用户。
  quote_char
    string    导入作业时，用户自定义引用字符。
  start_time
    integer    作业开始的时间。是单位为“毫秒”的时间戳。
  table_name
    string    记录其操作的表名称。类型为Import和Export作业才有“table_name”属性。
  tags.[N].key
    string    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  tags.[N].value
    string    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
  timestamp_format
    string    导入作业时，指定表的时间格式
  with_column_header
    boolean    导入作业时，导入的数据是否包括列名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_path": "s3a://DLI/computeCharging/test.csv",
  "data_type": "csv",
  "database_name": "iam_exist",
  "date_format": "yyyy-MM-dd",
  "delimiter": ",",
  "duration": 1623,
  "escape_char": "\\",
  "is_success": true,
  "job_id": "a85d7298-ecef-47f9-bb31-499d2099d112",
  "message": "",
  "owner": "iam_exist",
  "quote_char": "\"",
  "start_time": 1517385246111,
  "table_name": "DLI_table20",
  "timestamp_format": "yyyy-MM-dd HH:mm:ss",
  "with_column_header": false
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
