# ListTableDefinitions

查询指定表的表定义信息列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/list-table-definition`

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
    required    string    query    **参数解释** :
    数据库名称。
    **约束限制** :
    不涉及。
    **取值范围** :
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值** :
    不涉及。
  --table_name
    required    string    query    **参数解释** :
    表名称。
    **约束限制** :
    不涉及。
    **取值范围** :
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值** :
    不涉及。
  --schema_name
    optional    string    query    **参数解释** :
    schema名称。
    **约束限制** :
    不涉及。
    **取值范围** :
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值** :
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListTableDefinitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListTableDefinitions --skeleton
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
    "schema_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListTableDefinitions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_definitions.[N].schema_name
    string    **参数解释**:
    schema名称。
    **取值范围**:
    不涉及。
  table_definitions.[N].table_definition
    string    **参数解释**:
    数据库表定义信息。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "table_definitions": [
    {
      "schema_name": "public",
      "table_definition": "CREATE TABLE t1 (id INT);"
    },
    {
      "schema_name": "test_schema",
      "table_definition": "CREATE TABLE t2 (name VARCHAR(255));"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
