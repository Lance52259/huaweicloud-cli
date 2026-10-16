# UploadImportExcelTemplate

创建数据同步时支持Excel导入并进行校验。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/htap/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    HTAP标准版实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --file
    required    file    formData    **参数解释**：
    
    Excel文件上传。
    
    **约束限制**：
    
    Excel文件。
    
    **取值范围**：
    
    .xlsx文件。
    
    **默认取值**：
    
    不涉及。
  --selected_dbs
    required    string    formData    **参数解释**：
    
    用户选中的数据库名，用英文","隔开。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --template_type
    required    string    formData    **参数解释**：
    
    具体选择哪一种模板进行下载。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    import_async: Excel导入文件类型。
    
    **默认取值**：
    
    不涉及。
  --database_scope
    optional    string    formData    **参数解释**：
    
    数据库同步范围。
    
    **约束限制**：
    
    必须选择实例级同步。
    
    **取值范围**：
    
    - true：所有库。
    - false：部分库。
    
    **默认取值**：
    
    部分库。
  --is_instance_level
    optional    string    formData    **参数解释**：
    
    判断是否是实例级同步。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：实例级同步。
    - false: 非实例级同步。
    
    **默认取值**：
    
    false。
  --is_support_regexp
    optional    string    formData    **参数解释**：
    
    是否支持标配符。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true: 支持标配符。
    - false: 不支持标配符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB UploadImportExcelTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UploadImportExcelTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "database_scope": "value",
    "file": "path/to/file",
    "is_instance_level": "value",
    "is_support_regexp": "value",
    "selected_dbs": "value",
    "template_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UploadImportExcelTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    **参数解释**：
    
    Excel导入返回状态。
    
    **取值范围**：
    
    - true: 导入成功。
    - false： 导入失败。
  processed_rows
    integer    **参数解释**：
    
    已处理的行数。 
    
    **取值范围**：
    
    不涉及。
  error_tables.[N].message
    string    **参数解释**：
    
    Excel导入失败的对象信息。
    
    **取值范围**：
    
    不涉及。
  error_tables.[N].database_name
    string    **参数解释**：
    
    Excel导入失败的数据库名。 
    
    **取值范围**：
    
    不涉及。
  error_tables.[N].table_name
    string    **参数解释**：
    
    Excel导入失败的表名。 
    
    **取值范围**：
    
    不涉及。
  error_tables.[N].row_number
    integer    **参数解释**：
    
    Excel导入失败的行。
    
    **取值范围**：
    
    不涉及。
  error_tables.[N].full_description
    string    **参数解释**：
    
    Excel导入失败的错误信息描述。
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].db_name
    string    **参数解释**：
    
    Excel导入成功的数据库名。 
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].table_name
    string    **参数解释**：
    
    Excel导入成功的表名。 
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].config_name
    string    **参数解释**：
    
    Excel导入成功的表配置。 
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].row_number
    integer    **参数解释**：
    
    Excel导入成功的行数。 
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].full_table_name
    string    **参数解释**：
    
    Excel导入成功的表全名。 
    
    **取值范围**：
    
    不涉及。
  success_tables.[N].valid
    boolean    **参数解释**：
    
    Excel信息是否合规。 
    
    **取值范围**：
    
    - true：校验结果合规。
    - false：校验结果不合规。
  error_count
    integer    **参数解释**：
    
    Excel导入验证失败的行数。 
    
    **取值范围**：
    
    不涉及。
  success_count
    integer    **参数解释**：
    
    Excel导入验证成功的行数。 
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_count": 0,
  "error_tables": [],
  "processed_rows": 6,
  "success": true,
  "success_count": 6,
  "success_tables": [
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.group_mapping_rules",
      "row_number": 3,
      "table_name": "group_mapping_rules",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.plan_directives",
      "row_number": 4,
      "table_name": "plan_directives",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.resource_plans",
      "row_number": 5,
      "table_name": "resource_plans",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant",
      "row_number": 6,
      "table_name": "tenant",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant_db",
      "row_number": 7,
      "table_name": "tenant_db",
      "valid": true
    },
    {
      "config_name": "",
      "db_name": "db1",
      "full_table_name": "db1.tenant_resource_configs",
      "row_number": 8,
      "table_name": "tenant_resource_configs",
      "valid": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
