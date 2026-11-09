# UpdateCodeTableValues

编辑码表字段值。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/code-tables/{{id}}/values`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --id
    required    string    path    实体ID，ID字符串。
  --to_add.[N].code_table_field_values.[N].description
    optional    string    body    描述。
  --to_add.[N].code_table_field_values.[N].fd_id
    optional    string    body    所属码表属性ID，ID字符串。
  --to_add.[N].code_table_field_values.[N].fd_value
    optional    string    body    码表属性值。
  --to_add.[N].code_table_field_values.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_add.[N].code_table_field_values.[N].ordinal
    optional    integer    body    序号。
  --to_add.[N].code_table_id
    optional    string    body    所属码表ID，ID字符串。
  --to_add.[N].count_field_values
    optional    integer    body    码表属性值总数。
  --to_add.[N].data_type
    optional    string    body    字段类型。
  --to_add.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --to_add.[N].description
    optional    string    body    描述。
  --to_add.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --to_add.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_add.[N].is_unique_key
    optional    boolean    body    是否唯一。
  --to_add.[N].name_ch
    optional    string    body    字段名，中文。
  --to_add.[N].name_en
    optional    string    body    字段名，英文。
  --to_add.[N].ordinal
    optional    integer    body    序号。
  --to_modify.[N].code_table_field_values.[N].description
    optional    string    body    描述。
  --to_modify.[N].code_table_field_values.[N].fd_id
    optional    string    body    所属码表属性ID，ID字符串。
  --to_modify.[N].code_table_field_values.[N].fd_value
    optional    string    body    码表属性值。
  --to_modify.[N].code_table_field_values.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_modify.[N].code_table_field_values.[N].ordinal
    optional    integer    body    序号。
  --to_modify.[N].code_table_id
    optional    string    body    所属码表ID，ID字符串。
  --to_modify.[N].count_field_values
    optional    integer    body    码表属性值总数。
  --to_modify.[N].data_type
    optional    string    body    字段类型。
  --to_modify.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --to_modify.[N].description
    optional    string    body    描述。
  --to_modify.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --to_modify.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_modify.[N].is_unique_key
    optional    boolean    body    是否唯一。
  --to_modify.[N].name_ch
    optional    string    body    字段名，中文。
  --to_modify.[N].name_en
    optional    string    body    字段名，英文。
  --to_modify.[N].ordinal
    optional    integer    body    序号。
  --to_remove.[N].code_table_field_values.[N].description
    optional    string    body    描述。
  --to_remove.[N].code_table_field_values.[N].fd_id
    optional    string    body    所属码表属性ID，ID字符串。
  --to_remove.[N].code_table_field_values.[N].fd_value
    optional    string    body    码表属性值。
  --to_remove.[N].code_table_field_values.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_remove.[N].code_table_field_values.[N].ordinal
    optional    integer    body    序号。
  --to_remove.[N].code_table_id
    optional    string    body    所属码表ID，ID字符串。
  --to_remove.[N].count_field_values
    optional    integer    body    码表属性值总数。
  --to_remove.[N].data_type
    optional    string    body    字段类型。
  --to_remove.[N].data_type_extend
    optional    string    body    数据类型扩展字段。
  --to_remove.[N].description
    optional    string    body    描述。
  --to_remove.[N].domain_type
    optional    string    body    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  --to_remove.[N].id
    optional    string    body    码表字段ID，ID字符串。
  --to_remove.[N].is_unique_key
    optional    boolean    body    是否唯一。
  --to_remove.[N].name_ch
    optional    string    body    字段名，中文。
  --to_remove.[N].name_en
    optional    string    body    字段名，英文。
  --to_remove.[N].ordinal
    optional    integer    body    序号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateCodeTableValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateCodeTableValues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "to_add": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ],
    "to_modify": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ],
    "to_remove": [
      {
        "code_table_field_values": [
          {
            "description": "string",
            "fd_id": "string",
            "fd_value": "string",
            "id": "string",
            "ordinal": 0
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateCodeTableValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.[N].id
    string    码表字段ID，ID字符串。
  data.value.[N].code_table_id
    string    所属码表ID，ID字符串。
  data.value.[N].ordinal
    integer    序号。
  data.value.[N].name_en
    string    字段名，英文。
  data.value.[N].name_ch
    string    字段名，中文。
  data.value.[N].description
    string    描述。
  data.value.[N].data_type
    string    字段类型。
  data.value.[N].domain_type
    string    字段类型所属域。
    枚举值：
      - NUMBER: 数字类型
      - STRING: 字符类型
      - DATETIME: 日期类型
      - BLOB: 大对象(BLOB)
      - OTHER: 其它类型
  data.value.[N].data_type_extend
    string    数据类型扩展字段。
  data.value.[N].is_unique_key
    boolean    是否唯一。
  data.value.[N].code_table_field_values.[N].id
    string    码表字段ID，ID字符串。
  data.value.[N].code_table_field_values.[N].fd_id
    string    所属码表属性ID，ID字符串。
  data.value.[N].code_table_field_values.[N].fd_value
    string    码表属性值。
  data.value.[N].code_table_field_values.[N].ordinal
    integer    序号。
  data.value.[N].code_table_field_values.[N].description
    string    描述。
  data.value.[N].count_field_values
    integer    码表属性值总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": [
      {
        "code_table_field_values": [
          {
            "description": null,
            "fd_id": "77534",
            "fd_value": "taxi",
            "id": "14829936",
            "ordinal": 1
          }
        ],
        "code_table_id": "string",
        "count_field_values": 0,
        "data_type": "string",
        "data_type_extend": "string",
        "description": "string",
        "domain_type": "NUMBER",
        "id": "string",
        "is_unique_key": true,
        "name_ch": "string",
        "name_en": "string",
        "ordinal": 0
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
