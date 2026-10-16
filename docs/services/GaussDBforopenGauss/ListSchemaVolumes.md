# ListSchemaVolumes

查询指定数据库中schema占用空间大小列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/schema-volume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --database_name
    required    string    query    **参数解释**:
    数据库名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。
    **约束限制**:
    不能为负数
    **取值范围**:
    最小值为1，最大值为200。
    **默认取值**:
    默认为200。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    必须为数字，不能为负数。
    **取值范围**:
    0 - 10000
    **默认取值**:
    0
  --schema_name
    optional    string    query    **参数解释**:
    schema的名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSchemaVolumes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSchemaVolumes --skeleton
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
    "limit": 1,
    "offset": 1,
    "schema_name": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSchemaVolumes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schema_volumes.[N].schema_size
    string    **参数解释**:
    schema的大小。
    **取值范围**:
    不涉及。
  schema_volumes.[N].table_count
    string    **参数解释**:
    schema拥有的表数量。
    **取值范围**:
    不涉及。
  schema_volumes.[N].user_name
    string    **参数解释**:
    schema所属用户名称。
    **取值范围**:
    不涉及。
  schema_volumes.[N].schema_name
    string    **参数解释**:
    schema名称空间的名称。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    总数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "schema_name": "pg_catalog",
    "schema_size": "33 MB",
    "table_count": "167",
    "user_name": "rdsAdmin"
  },
  {
    "schema_name": "snapshot",
    "schema_size": "30 MB",
    "table_count": "65",
    "user_name": "rdsAdmin"
  },
  {
    "schema_name": "information_schema",
    "schema_size": "344 kB",
    "table_count": "7",
    "user_name": "rdsAdmin"
  },
  {
    "schema_name": "dbe_pldeveloper",
    "schema_size": "24 kB",
    "table_count": "1",
    "user_name": "rdsAdmin"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
