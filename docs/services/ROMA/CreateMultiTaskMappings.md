# CreateMultiTaskMappings

创建组合任务映射

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}/mappings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_id
    required    string    path    任务ID
  --source_datasource_id
    required    string    body    源端数据源ID
  --target_datasource_id
    required    string    body    目标端数据源ID
  --ext_info.server_id
    optional    string    body    Mysql的ServerID
  --mapping_columns.[N].source_column
    optional    string    body    源端字段
  --mapping_columns.[N].source_column_length
    optional    string    body    源端字段长度
  --mapping_columns.[N].source_column_type
    optional    string    body    源端字段类型
  --mapping_columns.[N].target_column
    optional    string    body    目标端字段
  --mapping_columns.[N].target_column_length
    optional    string    body    目标端字段长度
  --mapping_columns.[N].target_column_type
    optional    string    body    目标端字段类型
  --source_columns.[N].field_length
    optional    string    body    字段长度
  --source_columns.[N].field_name
    optional    string    body    字段名
  --source_columns.[N].field_type
    optional    string    body    字段类型
  --source_table
    optional    string    body    源表名
  --target_columns.[N].field_length
    optional    string    body    字段长度
  --target_columns.[N].field_name
    optional    string    body    字段名
  --target_columns.[N].field_type
    optional    string    body    字段类型
  --target_table
    optional    string    body    目标表名
```

## 请求示例

1. 执行 `hcloud ROMA CreateMultiTaskMappings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateMultiTaskMappings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ext_info": {
      "server_id": "value"
    },
    "mapping_columns": [
      {
        "source_column": "value",
        "source_column_length": "value",
        "source_column_type": "value",
        "target_column": "value",
        "target_column_length": "value",
        "target_column_type": "value"
      }
    ],
    "source_columns": [
      {
        "field_length": "value",
        "field_name": "value",
        "field_type": "value"
      }
    ],
    "source_datasource_id": "value",
    "source_table": "value",
    "target_columns": [
      {
        "field_length": "value",
        "field_name": "value",
        "field_type": "value"
      }
    ],
    "target_datasource_id": "value",
    "target_table": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud ROMA CreateMultiTaskMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mapping_id
    string    映射唯一ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
