# RetryBinlogPart

重试binlog解析任务部分

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/retry-part`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DAS RetryBinlogPart --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS RetryBinlogPart --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "column_list": [
      {
        "character_set_name": "value",
        "column_name": "value",
        "data_type": "value",
        "primary_key": true
      }
    ],
    "db_name": "value",
    "error_id": [
      {}
    ],
    "table_name": "value",
    "task_id": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS RetryBinlogPart --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
