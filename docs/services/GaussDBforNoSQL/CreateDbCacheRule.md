# CreateDbCacheRule

创建内存加速规则。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dbcache/rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dbcache_mapping_id
    required    string    body    内存加速映射ID。
  --key_columns.[N]
    required    array<string>    body    映射的key使用的column列表。
  --key_prefix
    required    string    body    键前缀。最长限制1024字符。需确保key_prefix和target_database在当前映射下唯一。
  --key_separator
    required    string    body    映射的key分隔符。只允许一个字符。
  --name
    required    string    body    内存加速规则名称。不超过256字符，需要确保在当前映射下唯一。
  --source_db_schema
    required    string    body    源端数据库。
  --source_db_table
    required    string    body    源端数据表。
  --storage_type
    required    string    body    目标数据存储类型。 取值为： hash。
  --target_database
    required    string    body    目标数据库。取值范围： [0-999]。
  --value_columns.[N]
    required    array<string>    body    映射的value使用的column列表。
  --ttl
    optional    string    body    key的生存时间。单位:ms。不传该值，默认取2592000000，表示30天。
  --value_separator
    optional    string    body    映射的value分隔符。只允许一个字符。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CreateDbCacheRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateDbCacheRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dbcache_mapping_id": "value",
    "key_columns": [
      {}
    ],
    "key_prefix": "value",
    "key_separator": "value",
    "name": "value",
    "source_db_schema": "value",
    "source_db_table": "value",
    "storage_type": "value",
    "target_database": "value",
    "ttl": "value",
    "value_columns": [
      {}
    ],
    "value_separator": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateDbCacheRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    内存加速规则ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
