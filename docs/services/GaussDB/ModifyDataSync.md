# ModifyDataSync

修改StarRocks数据同步配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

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
  --instance_id
    required    string    path    **参数解释**：
    
    StarRocks实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认值**：
    
    不涉及。
  --database_repl_scope
    optional    string    body    **参数解释**：
    
    库同步范围。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - all：同步全部库。
    - part：同步部分库。
    
    **默认取值**：
    
    part。
  --db_configs.[N].param_name
    optional    string    body    参数名。
  --db_configs.[N].value
    optional    string    body    参数值。
  --is_instance_level_sync
    optional    string    body    **参数解释**：
    
    是否支持实例级同步。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：是。
    - false：否。
    
    **默认取值**：
    
    false。
  --is_support_reg_exp
    optional    string    body    **参数解释**：
    
    是否支持通配符。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：支持通配符。
    - false：不支持通配符。
    
    **默认取值**：
    
    false。
  --source_database_name
    optional    string    body    **参数解释**：
    
    TaurusDB数据库名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    字符长度限制3~1024位，仅支持英文大小写字母、数字以及下划线。
    
    **默认值**：
    
    不涉及。
  --source_instance_id
    optional    string    body    **参数解释**：
    
    TaurusDB实例ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认值**：
    
    不涉及。
  --source_node_id
    optional    string    body    **参数解释**：
    
    TaurusDB只读节点ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为no07，长度为36个字符。
    
    **默认值**：
    
    不涉及。
  --table_repl_config.repl_scope
    optional    string    body    表同步范围。all:全量同步，part:部分同步。
  --table_repl_config.repl_type
    optional    string    body    表同步类型。include_tables:白名单,exclude_tables:黑名单。
  --table_repl_config.tables.[N]
    optional    array<string>    body    白名单或黑名单的表范围。
  --tables_configs.[N].table_config
    optional    string    body    表配置值。
  --tables_configs.[N].table_name
    optional    string    body    表名。
  --target_database_name
    optional    string    body    **参数解释**：
    
    目标数据库名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    长度限制3~128位，仅支持英文大小写字母、数字以及下划线。
    
    **默认值**：
    
    不涉及。
  --task_name
    optional    string    body    **参数解释**：
    
    数据同步任务名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    长度限制3~128位，仅支持英文大小写字母、数字以及下划线。
    
    **默认值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ModifyDataSync --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyDataSync --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_repl_scope": "value",
    "db_configs": [
      {
        "param_name": "value",
        "value": "value"
      }
    ],
    "is_instance_level_sync": "value",
    "is_support_reg_exp": "value",
    "source_database_name": "value",
    "source_instance_id": "value",
    "source_node_id": "value",
    "table_repl_config": {
      "repl_scope": "value",
      "repl_type": "value",
      "tables": [
        {}
      ]
    },
    "tables_configs": [
      {
        "table_config": "value",
        "table_name": "value"
      }
    ],
    "target_database_name": "value",
    "task_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyDataSync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_database_name
    string    **参数解释**：
    
    TaurusDB数据库名。
    
    **取值范围**：
    
    长度限制3~1024位，仅支持英文大小写字母、数字以及下划线。
  target_database_name
    string    **参数解释**：
    
    目标数据库名。
    
    **取值范围**：
    
    长度限制3~1024位，仅支持英文大小写字母、数字以及下划线。
  source_db_config_check_results.[N].param_name
    string    参数名。
  source_db_config_check_results.[N].value
    string    参数值。
  source_db_config_check_results.[N].check_result
    string    校验结果。
  tbl_config_check_results.[N].table_name
    string    表名。
  tbl_config_check_results.[N].table_config
    string    表配置项。
  tbl_config_check_results.[N].check_result
    string    校验结果。
  task_name
    string    **参数解释**：
    
    同步任务名称。
    
    **取值范围**：
    
    长度限制3~128位，仅支持英文大小写字母、数字以及下划线。
  job_id
    string    **参数解释**：
    
    修改同步配置工作流ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "job_id",
  "source_database_name": "source_database_name",
  "source_db_config_check_results": [
    {
      "check_result": "success",
      "param_name": "enable_chunk_level_dump",
      "value": "false"
    },
    {
      "check_result": "success",
      "param_name": "snapshot_with_lock",
      "value": "true"
    }
  ],
  "target_database_name": "target_database_name",
  "task_name": "task",
  "tbl_config_check_results": [
    {
      "check_result": "success",
      "table_config": "order by id",
      "table_name": "table"
    }
  ]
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
