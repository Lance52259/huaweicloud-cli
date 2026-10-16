# ListDatabaseSchemas

查询指定实例的数据库SCHEMA列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/schemas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --db_name
    required    string    query    数据库名称。
  --limit
    optional    integer    query    每页显示的条目数量,取值范围[1, 100]。
  --offset
    optional    integer    query    偏移量表示从此偏移量开始查询, offset大于等于0。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListDatabaseSchemas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  database_schemas.[N].schema_name
    string    schema名称。
  database_schemas.[N].owner
    string    schema所属用户。
  total_count
    integer    数据库schema总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_schemas": [
    {
      "owner": "root",
      "schema_name": "rds-test"
    },
    {
      "owner": "root",
      "schema_name": "testdb1"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
