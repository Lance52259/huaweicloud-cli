# RetryBinlogPart

重试binlog解析任务部分

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/retry-part`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --task_id
    required    integer    body    binlog解析任务ID
  --column_list.[N].character_set_name
    optional    string    body    字符集名称
  --column_list.[N].column_name
    optional    string    body    列名称
  --column_list.[N].data_type
    optional    string    body    数据类型
  --column_list.[N].primary_key
    optional    boolean    body    是否为主键
  --db_name
    optional    string    body    数据库名称
  --error_id.[N]
    optional    array<string>    body    binlog解析错误ID
  --table_name
    optional    string    body    数据库表名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS RetryBinlogPart --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS RetryBinlogPart --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "column_list": [
      {
        "character_set_name": "string",
        "column_name": "string",
        "data_type": "string",
        "primary_key": true
      }
    ],
    "db_name": "string",
    "error_id": [
      {}
    ],
    "table_name": "string",
    "task_id": 12345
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
hcloud DAS RetryBinlogPart --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    操作是否成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
