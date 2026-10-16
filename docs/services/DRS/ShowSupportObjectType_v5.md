# ShowSupportObjectType

查询任务支持的对象选择类型、列映射、支持搜索的对象类型等信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/object/support`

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
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowSupportObjectType/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_full_trans_support_object
    boolean    全量任务是否支持对象选择。
  is_incre_trans_support_object
    boolean    增量任务是否支持对象选择。
  is_full_incre_trans_support_object
    boolean    全量加增量任务是否支持对象选择。
  support_object_import_engine.[N]
    array<string>    支持对象导入的引引擎。
  is_support_column_mapping
    boolean    是否支持列映射。
  is_database_support_search
    boolean    库是否支持搜索。
  is_schema_support_search
    boolean    schema是否支持搜索。
  is_table_support_search
    boolean    表是否支持搜索。
  file_size
    string    对象导入支持的文件大小。
  previous_select
    string    上一次选择迁移对象或者同步对象的方式。
    - srcImportObject：当前任务上次选择的方式为导入方式
  import_level
    string    对象导入类型。
    - table：表级
    - database：库级
  is_import_cloumn
    boolean    取值：
    - true： 当前任务上次选择列加工方式为导入方式
    - false 或者 空：当前任务上次选择列加工方式为手动选择方式
  import_mapping_type
    string    文件导入映射场景。
    - table_mapping
    - topic_mapping
  is_import_unique_key
    boolean    唯一键信息是否导入。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_size": "5.0",
  "is_database_support_search": true,
  "is_full_incre_trans_support_object": false,
  "is_full_trans_support_object": false,
  "is_incre_trans_support_object": false,
  "is_support_column_mapping": false,
  "is_table_support_search": true,
  "support_object_import_engines": [
    "oracle-to-mrsKafka",
    "oracle-to-kafka"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
