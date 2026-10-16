# ListStarRocksDataReplicationConfigByDataBase

按目标库查询StarRocks数据同步配置信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/configuration/{{database}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --database
    required    string    path    **参数解释**：
    
    目标数据库名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    字符长度限制3~128位，仅支持英文大小写字母、数字以及下划线。
    
    **默认值**：
    
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    
    StarRocks实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ListStarRocksDataReplicationConfigByDataBase --cli-profile=profileName --project_id=value --X-Language=value --database=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_instance_id
    string    TaurusDB实例ID。
  source_node_id
    string    TaurusDB节点ID。
  database_info.database_name
    string    数据库名称。
  database_info.db_config_check_results.[N].param_name
    string    参数名。
  database_info.db_config_check_results.[N].value
    string    参数值。
  database_info.db_config_check_results.[N].check_result
    string    校验结果。
  table_infos.[N].table_name
    string    表名。
  table_infos.[N].table_config
    string    表配置项。
  table_infos.[N].check_result
    string    校验结果。
  table_repl_config.repl_type
    string    表同步类型。include_tables:白名单,exclude_tables:黑名单。
  table_repl_config.repl_scope
    string    表同步范围。all:全量同步，part:部分同步。
  table_repl_config.tables.[N]
    array<string>    白名单或黑名单的表范围。
  new_table_repl_config.repl_type
    string    表同步类型。include_tables:白名单,exclude_tables:黑名单。
  new_table_repl_config.repl_scope
    string    表同步范围。all:全量同步，part:部分同步。
  new_table_repl_config.tables.[N]
    array<string>    白名单或黑名单的表范围。
  target_database_name
    string    目标数据库名。
  is_tables_change
    boolean    同步任务表是否变化。
  last_error_of_alter_table
    string    最近一次alter table的异常信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_info": {
    "database_name": "database_name",
    "db_config_check_results": [
      {
        "check_result": "success",
        "param_name": "default_isolation_level",
        "value": "QUERY_SNAPSHOT"
      },
      {
        "check_result": "failed",
        "param_name": "enable_snapshots",
        "value": "true"
      }
    ]
  },
  "is_tables_change": false,
  "last_error_of_alter_table": "",
  "new_table_repl_config": {},
  "source_instance_id": "source_instance_id",
  "source_node_id": "source_node_id",
  "table_infos": [],
  "table_repl_config": {
    "repl_scope": "all",
    "repl_type": "exclude_tables",
    "tables": []
  },
  "target_database_name": "target_database_name"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
