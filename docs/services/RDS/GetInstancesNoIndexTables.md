# GetInstancesNoIndexTables

查询无索引表诊断数据

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/no-index-tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --newest
    required    boolean    query    指定查询是否应侧重于检索最新或最新的特殊表。
  --table_type
    required    string    query    表格类型。
  --limit
    optional    string    query    查询记录数。
  --offset
    optional    string    query    索引位置，偏移量。
```

## 请求示例

1. 执行 `hcloud RDS GetInstancesNoIndexTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS GetInstancesNoIndexTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "newest": true,
    "offset": "value",
    "table_type": "value"
  }
}
```

```bash
hcloud RDS GetInstancesNoIndexTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  last_diagnose_timestamp
    Integer    指定时间戳格式的时间。
  tables
    array    特殊表格列表。
  tables.db_name
    string    指定数据库名称。
  tables.schema_name
    string    指定模式名称。
  tables.table_name
    string    指定表名。
  total_count
    Integer    指定表的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "last_diagnose_timestamp": "string",
  "tables": [
    {
      "db_name": "string",
      "schema_name": "string",
      "table_name": "string"
    }
  ],
  "total_count": "string"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
