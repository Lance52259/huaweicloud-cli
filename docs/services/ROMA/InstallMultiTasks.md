# InstallMultiTasks

初始化组合任务，分配任务ID，初始化映射等

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/init`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --auto_mapping
    optional    boolean    body    是否自动建立源端到目标端映射
  --ext_info.server_id
    optional    string    body    Mysql的ServerID
  --source_datasource_id
    optional    string    body    源端数据源ID
  --target_datasource_id
    optional    string    body    目标端数据源ID
  --task_id
    optional    string    body    任务ID，可以为空，为空时自动分配任务ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA InstallMultiTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA InstallMultiTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_mapping": false,
    "ext_info": {
      "server_id": 1111
    },
    "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
    "task_id": "value"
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
hcloud ROMA InstallMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].ext_info.server_id
    string    Mysql的ServerID
  [N].task_id
    string    任务ID
  [N].source_datasource_id
    string    源端数据源ID
  [N].target_datasource_id
    string    目标端数据源ID
  [N].source_group
    string    源端组
  [N].target_group
    string    目标端组
  [N].source_ds_id
    string    源端数据源ID
  [N].target_ds_id
    string    目标端数据源ID
  [N].source_instance_id
    string    源端实例ID
  [N].target_instance_id
    string    目标端实例ID
  [N].source_app_id
    string    源端数据源所属集成应用ID
  [N].target_app_id
    string    目标端数据源所属集成应用ID
  [N].source_datasource_name
    string    源端数据源的名称
  [N].target_datasource_name
    string    目标端数据源的名称
  [N].source_datasource_type
    string    源端数据源的类型
  [N].target_datasource_type
    string    目标端数据源的类型
  [N].mappings.[N].id
    string    映射唯一ID
  [N].mappings.[N].source_table
    string    源表名
  [N].mappings.[N].target_table
    string    目标表名
  [N].mappings.[N].updated_time
    integer    上次修改时间
  [N].mappings.[N].mapping_percent
    integer    匹配度
  [N].mappings.[N].status
    string    映射状态
    - AUTO (自动映射)
    - MANUAL (手工新增)
    - ADD (自动新增)
    - UPDATE (更新)
    - DELETE (删除)
    - USING (使用中)
  [N].mappings.[N].source_columns.[N].field_name
    string    字段名
  [N].mappings.[N].source_columns.[N].field_type
    string    字段类型
  [N].mappings.[N].source_columns.[N].field_length
    string    字段长度
  [N].mappings.[N].target_columns.[N].field_name
    string    字段名
  [N].mappings.[N].target_columns.[N].field_type
    string    字段类型
  [N].mappings.[N].target_columns.[N].field_length
    string    字段长度
  [N].mappings.[N].mapping.[N].source_column
    string    源端字段
  [N].mappings.[N].mapping.[N].source_column_type
    string    源端字段类型
  [N].mappings.[N].mapping.[N].source_column_length
    string    源端字段长度
  [N].mappings.[N].mapping.[N].target_column
    string    目标端字段
  [N].mappings.[N].mapping.[N].target_column_type
    string    目标端字段类型
  [N].mappings.[N].mapping.[N].target_column_length
    string    目标端字段长度
  [N].mappings_total_count
    integer    映射关系总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "string"
]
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
