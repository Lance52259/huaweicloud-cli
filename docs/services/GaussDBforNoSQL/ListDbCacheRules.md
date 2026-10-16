# ListDbCacheRules

查询内存加速规则列表和详情。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dbcache/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dbcache_mapping_id
    required    string    query    内存加速映射ID。
  --limit
    optional    string    query    查询个数上限值。取值范围：1~100。不传该参数时，默认查询前100条信息。
  --offset
    optional    string    query    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。 取值必须为数字，不能为负数。
  --rule_id
    optional    string    query    内存加速规则ID。
  --rule_name
    optional    string    query    内存加速规则名称。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
  --source_db_schema
    optional    string    query    源端数据库名。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
  --source_db_table
    optional    string    query    源端数据表名。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListDbCacheRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dbcache_mapping_id": "value",
    "limit": "value",
    "offset": "value",
    "rule_id": "value",
    "rule_name": "value",
    "source_db_schema": "value",
    "source_db_table": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListDbCacheRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  dbcache_mapping_id
    string    内存加速映射ID。
  rules.[N].id
    string    内存加速规则ID。
  rules.[N].name
    string    内存加速规则名称。
  rules.[N].status
    string    内存加速规则状态。
    - normal,正常; 
    - createfail, 创建失败;
  rules.[N].source_db_schema
    string    源端数据库。
  rules.[N].source_db_table
    string    源端数据表。
  rules.[N].storage_type
    string    目标数据存储类型。取值为： hash。
  rules.[N].target_database
    string    目标数据库。
  rules.[N].key_columns.[N]
    array<string>    映射的key使用的column列表。
  rules.[N].value_columns.[N]
    array<string>    映射的value使用的column列表。
  rules.[N].ttl
    string    key的生存时间。单位:ms。不传该值，默认取-1，表示永久存储。
  rules.[N].key_separator
    string    映射的key分隔符。
  rules.[N].value_separator
    string    映射的value分隔符。
  rules.[N].key_prefix
    string    键前缀。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dbcache_mapping_id": "0231e002-d278-4df8-815c-8284164168e5",
  "rules": [
    {
      "id": "0231e002-d278-4df8-815c-8284164168e5",
      "key_columns": [
        "sno",
        "sname",
        "age"
      ],
      "key_separator": ":",
      "name": "dbcache_rule_01",
      "source_db_schema": "test",
      "source_db_table": "student_t",
      "status": "normal",
      "storage_type": "hash",
      "target_database": "0",
      "ttl": "10000",
      "value_columns": [
        "sno",
        "sname",
        "age"
      ]
    }
  ],
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
