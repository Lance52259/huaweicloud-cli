# ShowDataFilterRulesResult

获取数据过滤规则信息结果

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/filter-rules/result`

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
    required    string    path    数据迁移任务ID，用于指定要查询过滤规则的目标任务。
  --query_id
    optional    string    query    查询数据过滤规则结果请求ID，用于关联之前提交的查询过滤校验请求。
```

## 请求示例

```bash
hcloud DRS ShowDataFilterRulesResult/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  rules.[N].batch_id
    integer    数据过滤规则批次ID，标识同一批次内的多个过滤对象属于同一个规则配置。
  rules.[N].filter_object_list.[N].batch_id
    integer    数据过滤对象信息批次ID，与父级DataFilterRuleResp的batch_id关联，用于追溯对象归属的批次
  rules.[N].filter_object_list.[N].id
    string    数据过滤对象的唯一标识符，由对象层级结构（库名、表名、对象类型等）组合生成
  rules.[N].filter_object_list.[N].parent_id
    string    父级过滤对象的标识符，用于表示对象之间的层级归属关系（如列归属于表、表归属于库）。
  rules.[N].filter_object_list.[N].object_name
    string    数据过滤对象的名称，按object_type不同可为库名、表名或列名。
  rules.[N].filter_object_list.[N].object_alias_name
    string    数据过滤对象的映射名称（别名），在目标端数据库对象名与源端不一致时使用。
  rules.[N].filter_object_list.[N].object_type
    string    数据过滤对象的层级类型，标识当前过滤规则粒度级别。
  rules.[N].filter_object_list.[N].db_name
    string    数据过滤对象所属的数据库名称。
  rules.[N].filter_object_list.[N].schema_name
    string    数据过滤对象所属的schema名。
  rules.[N].filter_object_list.[N].table_name
    string    数据过滤对象所属的表名。
  rules.[N].filter_object_list.[N].is_data_filter
    string    标记该对象是否启用数据过滤。
  rules.[N].filter_object_list.[N].data_filter_type
    string    数据过滤的类型，标识使用的过滤策略。
  rules.[N].filter_object_list.[N].filter_condition
    string    数据过滤条件
  rules.[N].filter_object_list.[N].is_synchronized
    boolean    数据过滤条件是否已同步
  rules.[N].filter_rules_resp.source_filter_condition
    string    源数据库的过滤条件SQL表达式。
  rules.[N].filter_rules_resp.target_filter_condition
    string    目标数据库的过滤条件SQL表达式。
  rules.[N].filter_rules_resp.condition_separated
    string    标记源库和目标库过滤条件是否分开配置。
  rules.[N].advanced_setting_resp.db_name
    string    库名
  rules.[N].advanced_setting_resp.table_name
    string    表名
  rules.[N].advanced_setting_resp.col_names
    string    列名
  rules.[N].advanced_setting_resp.prim_key_or_indexes
    string    主键或唯一索引
  rules.[N].advanced_setting_resp.indexes
    string    优化查询所需的索引
  rules.[N].advanced_setting_resp.values
    string    过滤条件
  status
    string    查询过滤规则进度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rules": [
    {
      "advanced_setting_resp": null,
      "batch_id": 2,
      "filter_object_list": [
        {
          "batch_id": "2",
          "data_filter_type": "contentConditionalFilter",
          "db_name": "test_drs",
          "filter_condition": "id in (select id from test_drs.mysql5 where id \u003e 1)",
          "id": "test_drs-*-*-mysql3-*-*---conditionFilter--",
          "is_data_filter": true,
          "object_name": "--conditionFilter--",
          "object_type": "column",
          "parent_id": "test_drs-*-*-mysql3",
          "schema_name": null,
          "table_name": "mysql3"
        }
      ],
      "filter_rules_resp": {
        "condition_separated": false,
        "data_filter_type": "contentConditionalFilter",
        "source_filter_condition": "id in (select id from test_drs.mysql5 where id \u003e 1)",
        "target_filter_condition": null
      }
    },
    {
      "advanced_setting_resp": null,
      "batch_id": 1,
      "filter_object_list": [
        {
          "batch_id": "1",
          "data_filter_type": "contentConditionalFilter",
          "db_name": "test_drs",
          "filter_condition": "id in (select id from test_drs.mysql4 where id \u003e 1)",
          "id": "test_drs-*-*-mysql1-*-*---conditionFilter--",
          "is_data_filter": true,
          "object_name": "--conditionFilter--",
          "object_type": "column",
          "parent_id": "test_drs-*-*-mysql1",
          "schema_name": null,
          "table_name": "mysql3"
        },
        {
          "batch_id": "1",
          "data_filter_type": "contentConditionalFilter",
          "db_name": "test_drs",
          "filter_condition": "id in (select id from test_drs.mysql4 where id \u003e 1)",
          "id": "test_drs-*-*-mysql2-*-*---conditionFilter--",
          "is_data_filter": true,
          "object_name": "--conditionFilter--",
          "object_type": "column",
          "parent_id": "test_drs-*-*-mysql2",
          "schema_name": null,
          "table_name": "mysql3"
        }
      ],
      "filter_rules_resp": {
        "condition_separated": false,
        "source_filter_condition": "id in (select id from test_drs.mysql4 where id \u003e 1)",
        "target_filter_condition": null
      }
    }
  ],
  "status": "success",
  "total_count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
