# ListStarRocksDbParameters

查询StarRocks数据同步的库参数配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication/database-parameters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --add_task_scenario
    optional    string    query    **参数解释**：
    
    新增子任务的场景，用于区分库参数是否支持修改。
    
    **约束限制**：
    
    非必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认值**：
    
    不涉及。
  --main_task_name
    optional    string    query    **参数解释**：
    
    新增子任务相应的主任务名。
    
    **约束限制**：
    
    非必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ListStarRocksDbParameters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListStarRocksDbParameters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "add_task_scenario": "value",
    "main_task_name": "value"
  }
}
```

```bash
hcloud GaussDB ListStarRocksDbParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_parameters.[N].param_name
    string    参数名称。
  db_parameters.[N].data_type
    string    参数类型。
  db_parameters.[N].default_value
    string    参数默认值。
  db_parameters.[N].value_range
    string    参数取值范围。
  db_parameters.[N].description
    string    参数描述。
  db_parameters.[N].is_modifiable
    string    **参数解释**：
    
    新增子任务的场景，用于区分库参数是否支持修改。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_parameters": [
    {
      "data_type": "String",
      "default_value": "false",
      "description": "是否启用分片复制",
      "param_name": "enable_chunk_level_dump",
      "value_range": "true|false"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "获取全量快照时是否加锁，默认加锁",
      "param_name": "snapshot_with_lock",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "5000",
      "description": "批量提交超时时间，超时或buffer满就会提交数据",
      "param_name": "sync_commit_interval_ms",
      "value_range": "1000-60000"
    },
    {
      "data_type": "Integer",
      "default_value": "500000",
      "description": "每次提交最大行数",
      "param_name": "max_sync_commit_rows",
      "value_range": "500000-2000000"
    },
    {
      "data_type": "Integer",
      "default_value": "268435456",
      "description": "每次提交最大字节数",
      "param_name": "max_sync_commit_bytes",
      "value_range": "10485760-1610612736"
    },
    {
      "data_type": "Integer",
      "default_value": "1",
      "description": "全量同步线程数",
      "param_name": "max_full_sync_task_threads_num",
      "value_range": "1-2"
    },
    {
      "data_type": "Integer",
      "default_value": "0",
      "description": "每个分片的最大行数",
      "param_name": "max_rows_per_chunk",
      "value_range": "0-1000000"
    },
    {
      "data_type": "Integer",
      "default_value": "268435456",
      "description": "每个分片最大字节数",
      "param_name": "max_bytes_per_chunk",
      "value_range": "33554432-1073741824"
    },
    {
      "data_type": "Integer",
      "default_value": "86400",
      "description": "binlog保留时间，0表示不做限制，且该值要小于等于MySQL保留时间。",
      "param_name": "binlog_expire_logs_seconds",
      "value_range": "0-604800"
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
