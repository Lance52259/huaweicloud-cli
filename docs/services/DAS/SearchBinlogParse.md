# SearchBinlogParse

查看binlog解析详情

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --cur_page
    required    integer    body    页码
  --per_page
    required    integer    body    每页记录数
  --task_id
    required    integer    body    解析任务ID
  --column_list.[N].column_name
    optional    string    body    筛选条件字段名
  --column_list.[N].column_value
    optional    string    body    筛选条件值
  --db_name
    optional    string    body    数据库名称
  --end_time
    optional    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_time
    optional    integer    body    开始时间（Unix timestamp），单位：毫秒
  --table_name
    optional    string    body    表名称
  --type_list.[N]
    optional    array<string>    body    SQL类型列表。取值范围：insert、update、delete、ddl
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS SearchBinlogParse --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SearchBinlogParse --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "column_list": [
      {
        "column_name": "user_id",
        "column_value": "12345"
      }
    ],
    "cur_page": 1,
    "db_name": "test_db",
    "end_time": 1641081599000,
    "per_page": 10,
    "start_time": 1640995200000,
    "table_name": "test_table",
    "task_id": 12345,
    "type_list": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS SearchBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  event_list.[N].event_id
    integer    事件ID
  event_list.[N].file_name
    string    文件名称
  event_list.[N].position
    integer    解析位置
  event_list.[N].timestamp
    integer    事件发生时间，单位毫秒
  event_list.[N].db_name
    string    变更的数据库名称
  event_list.[N].table_name
    string    变更的表名称
  event_list.[N].sql_type
    string    变更的SQL类型。取值范围：insert、update、delete、ddl
  event_list.[N].sql_statement
    string    变更的SQL语句
  event_list.[N].column_names.[N]
    array<string>    变更的列名称列表
  event_list.[N].primary_keys.[N]
    array<string>    变更的主键列表
  event_list.[N].affect_rows
    integer    变更影响的行数
  event_list.[N].row_pairs.[N].before_row
    object    变更前的行数据
  event_list.[N].row_pairs.[N].after_row
    object    变更后的行数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
