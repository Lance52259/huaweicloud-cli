# CheckTableConfig

HTAP数据同步表配置校验。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/table-config-check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --db_configs.[N].param_name
    optional    string    body    参数名。
  --db_configs.[N].value
    optional    string    body    参数值。
  --is_create_task
    optional    string    body    是否创建同步任务
  --source_database_name
    optional    string    body    TaurusDB数据库名。
  --source_instance_id
    optional    string    body    TaurusDB实例ID。
  --source_node_id
    optional    string    body    TaurusDB只读节点ID。如为空，则取TaurusDB主节点ID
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
    optional    string    body    目标数据库名。字符长度限制3~128位，仅支持英文大小写字母、数字以及下划线。
  --task_name
    optional    string    body    同步任务名称。字符长度限制3~128位，仅支持英文大小写字母、数字以及下划线_。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CheckTableConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckTableConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_configs": [
      {
        "param_name": "string",
        "value": "string"
      }
    ],
    "is_create_task": "string",
    "source_database_name": "string",
    "source_instance_id": "string",
    "source_node_id": "string",
    "table_repl_config": {
      "repl_scope": "all",
      "repl_type": "include_tables",
      "tables": [
        {}
      ]
    },
    "tables_configs": [
      {
        "table_config": "string",
        "table_name": "string"
      }
    ],
    "target_database_name": "string",
    "task_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CheckTableConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  source_database_name
    string    TaurusDB数据库名。
  target_database_name
    string    目标数据库名。
  tbl_config_check_results.[N].table_name
    string    表名。
  tbl_config_check_results.[N].table_config
    string    表配置项。
  tbl_config_check_results.[N].check_result
    string    校验结果。
  task_name
    string    同步任务名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
  "target_database_name": "",
  "target_db_config_check_results": []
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
