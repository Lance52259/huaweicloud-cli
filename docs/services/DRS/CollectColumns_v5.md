# CollectColumns

采集指定数据库表的列信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/job/{{job_id}}/columns/collect`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --db_object_infos.[N].db_name
    required    string    body    数据库名称。
  --db_object_infos.[N].table_name
    required    string    body    数据库表名称。
  --db_object_infos.[N].schema_name
    optional    string    body    数据库schema名称。
  --is_force_refresh
    optional    boolean    body    是否从Node获取最新的列信息
```

## 请求示例

1. 执行 `hcloud DRS CollectColumns/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CollectColumns/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_object_infos": [
      {
        "db_name": "value",
        "schema_name": "value",
        "table_name": "value"
      }
    ],
    "is_force_refresh": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CollectColumns/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    查询结果id
  status
    string    查询状态
    pending：处理中
    failed：失败
    success：成功
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "status": "pending"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10030016",
  "error_msg": "Query column info failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
