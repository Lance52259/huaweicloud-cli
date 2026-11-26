# ListStarRocksDataReplicationConfigByDataBase

按目标库查询StarRocks数据同步配置信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/configuration/{{database}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构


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
