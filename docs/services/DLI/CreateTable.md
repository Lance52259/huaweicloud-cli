# CreateTable

该API用于创建新的表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/databases/{{database_name}}/tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    新增表所在的数据库名称。
  --columns.[N].column_name
    required    string    body    列的名称。
  --columns.[N].type
    required    string    body    列的数据类型。
  --data_location
    required    string    body    数据存储的地方，分VIEW视图，OBS表和DLI表。
  --table_name
    required    string    body    新增表名称。
  --columns.[N].description
    optional    string    body    列的描述信息。
  --columns.[N].is_partition_column
    optional    boolean    body    表示该列是否为分区列。“true”表示为分区列，“false”为非分区列，默认为“false”。
  --data_path
    optional    string    body    OBS表必选参数。新增OBS表数据的存储路径，必须是OBS上的路径，以s3a开头。
  --data_type
    optional    string    body    OBS表必选参数。新增OBS表数据的类型，目前支持：Parquet、ORC、CSV、JSON、Carbon和Avro格式。
  --date_format
    optional    string    body    OBS表非必选参数。用户自定义日期类型，默认格式为“yyyy-MM-dd”。只有CSV和JSON类型数据具有该属性。
  --delimiter
    optional    string    body    OBS表非必选参数。用户自定义数据分隔符。只有CSV类型数据具有该属性。
  --description
    optional    string    body    新增表的描述信息。
  --escape_char
    optional    string    body    OBS表非必选参数。用户自定义转义字符，默认为反斜杠（即"\\"）。只有CSV类型数据具有该属性。
  --quote_char
    optional    string    body    OBS表非必选参数。用户自定义引用字符，默认为双引号（即“\"”）。只有CSV类型数据具有该属性。
  --select_statement
    optional    string    body    VIEW视图必选参数，创建视图时的数据选择语句。语句中涉及表需要使用“表=库名.表名”的格式
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
  --timestamp_format
    optional    string    body    OBS表非必选参数。用户自定义时间类型。默认格式为“yyyy-MM-dd HH:mm:ss”。只有CSV和JSON类型数据具有该属性。
  --with_column_header
    optional    boolean    body    OBS表非必选参数。OBS表数据是否包含表头。只有CSV类型数据具有该属性。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "columns": [
      {
        "column_name": "column1",
        "description": "test",
        "is_partition_column": true,
        "type": "string"
      }
    ],
    "data_location": "OBS",
    "data_path": "s3a://obs/path1",
    "data_type": "csv",
    "date_format": "yyyy/MM/dd",
    "delimiter": ",",
    "description": "test",
    "escape_char": "\\\\",
    "quote_char": "\\\"",
    "select_statement": "select * from tb1.db1",
    "table_name": "tb1",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "timestamp_format": "yyyy/MM/dd hh:mm:ss",
    "with_column_header": true
  },
  "path": {
    "database_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "is_success": true,
  "message": "string"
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
