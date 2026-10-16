# SearchErrorInfo4Api

查看binlog解析错误信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/search-error-info`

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
    required    integer    query    解析任务ID
  --db_name
    optional    string    query    数据库名称
  --file_name
    optional    string    query    文件名称
  --table_name
    optional    string    query    表名称
```

## 请求示例

1. 执行 `hcloud DAS SearchErrorInfo4Api --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SearchErrorInfo4Api --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "file_name": "value",
    "table_name": "value",
    "task_id": 1
  }
}
```

```bash
hcloud DAS SearchErrorInfo4Api --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  error_trans_infos.[N].id
    integer    解析任务ID
  error_trans_infos.[N].file_name
    string    文件名称
  error_trans_infos.[N].object_key
    string    对象键
  error_trans_infos.[N].begin_position
    integer    解析开始位置
  error_trans_infos.[N].end_position
    integer    解析结束位置
  error_trans_infos.[N].db_name
    string    数据库名称
  error_trans_infos.[N].tb_name
    string    表名称
  error_trans_infos.[N].create_time
    string    任务创建时间，单位毫秒
  error_trans_infos.[N].error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
