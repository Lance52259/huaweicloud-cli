# CreateMultiTaskMappings

创建组合任务映射

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}/mappings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateMultiTaskMappings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateMultiTaskMappings --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ext_info": {
      "server_id": "1111"
    },
    "mapping_columns": [
      {
        "source_column": "ID",
        "source_column_length": "100",
        "source_column_type": "VARCHAR",
        "target_column": "ID",
        "target_column_length": "100",
        "target_column_type": "VARCHAR"
      }
    ],
    "source_columns": [
      {
        "field_length": "100",
        "field_name": "ID",
        "field_type": "VARCHAR"
      }
    ],
    "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "source_table": "Schema.Table1",
    "target_columns": [
      {
        "field_length": "100",
        "field_name": "ID",
        "field_type": "VARCHAR"
      }
    ],
    "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "target_table": "Schema.Table2"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateMultiTaskMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
