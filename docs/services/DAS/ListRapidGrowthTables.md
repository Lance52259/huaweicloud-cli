# ListRapidGrowthTables

获取快速增长表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-rapid-growth-tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    query    数据库引擎类型
  --database_name
    optional    string    query    数据库名称
  --keyword
    optional    string    query    关键字
```

## 请求示例

1. 执行 `hcloud DAS ListRapidGrowthTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListRapidGrowthTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "engine_type": "value",
    "keyword": "value"
  }
}
```

```bash
hcloud DAS ListRapidGrowthTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tables.[N].db_name
    string    库名
  tables.[N].table_name
    string    表名
  tables.[N].growth
    number    增长量，单位MB
  threshold
    integer    诊断阈值
  last_diagnose_timestamp
    integer    上次诊断时间
  first2_last_timestamp
    integer    最近一次诊断时间
  second2_last_timestamp
    integer    最近第二次诊断时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
