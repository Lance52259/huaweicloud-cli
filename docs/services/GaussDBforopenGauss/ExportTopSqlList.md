# ExportTopSqlList

导出TopSQL列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/top-sql-list/export`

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
    不涉及
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    required    integer    body    **参数解释**:
    结束时间。
    **约束限制**:
    13位UNIX时间戳格式，单位是毫秒，时区是UTC。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --instance_id
    required    string    body    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_ids.[N]
    required    array<string>    body    **参数解释**:
    节点ID
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --start_time
    required    integer    body    **参数解释**:
    起始时间。
    **约束限制**:
    13位UNIX时间戳格式，单位是毫秒，时区是UTC。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --db_name
    optional    string    body    **参数解释**:
    Top SQL的数据库名。
    **约束限制**:
    引擎版本8.200及以上显示。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --end_time_utc
    optional    string    body    **参数解释**:
    结束时间。
    **约束限制**:
    UTC时间。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --multi_queries.[N].condition
    optional    string    body    **参数解释**:
    组合条件类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    仅限字符串："AND"、"OR"。
    **默认取值**:
    不涉及。
  --multi_queries.[N].is_fuzzy
    optional    boolean    body    **参数解释**:
    多个过滤检索条件内容集合。
    **约束限制**:
    只支持为true进行模糊查询。
    **取值范围**:
    - true：模糊查询。
    - false：精确匹配。
    
    **默认取值**:
    true
  --multi_queries.[N].name
    optional    string    body    **参数解释**：
    查询字段名称。
    **约束限制**：
    只支持字符串"query"。
    **取值范围**：
    由英文字母（大小写）、数字或下划线组成，长度为 1 至 128 个字符。
    **默认取值**：
    不涉及。
  --multi_queries.[N].values.[N]
    optional    array<string>    body    **参数解释**:
    多个过滤检索条件内容集合。由 1 至 5 个字符串组成的列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_id
    optional    string    body    **参数解释**:
    Top SQL的归一化SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_text
    optional    string    body    **参数解释**:
    Top SQL的SQL文本，例如 select pg_sleep(5)。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --start_time_utc
    optional    string    body    **参数解释**:
    起始时间。
    **约束限制**:
    UTC时间。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --support_system
    optional    boolean    body    **参数解释**:
    是否支持展示系统用户。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：支持展示系统用户。
    - false：不支持展示系统用户。
    
    **默认取值**:
    不涉及
  --user_name
    optional    string    body    **参数解释**:
    Top SQL的用户名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ExportTopSqlList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ExportTopSqlList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_name": "value",
    "end_time": 1,
    "end_time_utc": "value",
    "instance_id": "value",
    "multi_queries": [
      {
        "condition": "value",
        "is_fuzzy": true,
        "name": "value",
        "values": [
          {}
        ]
      }
    ],
    "node_ids": [
      {}
    ],
    "sql_id": "value",
    "sql_text": "value",
    "start_time": 1,
    "start_time_utc": "value",
    "support_system": true,
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExportTopSqlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
