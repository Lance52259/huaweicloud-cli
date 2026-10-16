# CreateStandardTemplate

创建当前工作空间下的数据标准模板自定义项。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/standards/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --actived
    required    boolean    body    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  --fd_name
    required    string    body    属性名称。
  --create_by
    optional    string    body    创建人。
  --create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --description
    optional    string    body    属性描述。
  --descriptionEn
    optional    string    body    属性英文描述。
  --disabled
    optional    boolean    body    是否禁用。
  --displayed_name
    optional    string    body    前端展示名。
  --displayed_name_en
    optional    string    body    前端展示名英文。
  --fd_name_en
    optional    string    body    属性英文名称。
  --field_type
    optional    integer    body    字段类型，0表示系统字段， 1表示自定义字段。
  --id
    optional    string    body    数据标准ID，ID字符串。
  --label
    optional    string    body    属性标签。
  --optional_values
    optional    string    body    允许值。
  --required
    optional    boolean    body    是否必填。true：必填，false：非必填。
  --searchable
    optional    boolean    body    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  --update_by
    optional    string    body    更新人。
  --update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateStandardTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateStandardTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actived": true,
    "create_by": "value",
    "create_time": "value",
    "description": "value",
    "descriptionEn": "value",
    "disabled": true,
    "displayed_name": "value",
    "displayed_name_en": "value",
    "fd_name": "value",
    "fd_name_en": "value",
    "field_type": 1,
    "id": "value",
    "label": "value",
    "optional_values": "value",
    "required": true,
    "searchable": true,
    "update_by": "value",
    "update_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateStandardTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.fd_name
    string    属性名称。
  data.value.fd_name_en
    string    属性英文名称。
  data.value.description
    string    属性描述。
  data.value.descriptionEn
    string    属性英文描述。
  data.value.label
    string    属性标签。
  data.value.disabled
    boolean    是否禁用。
  data.value.id
    string    数据标准ID，ID字符串。
  data.value.actived
    boolean    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  data.value.required
    boolean    是否必填。true：必填，false：非必填。
  data.value.searchable
    boolean    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  data.value.optional_values
    string    允许值。
  data.value.field_type
    integer    字段类型，0表示系统字段， 1表示自定义字段。
  data.value.displayed_name
    string    前端展示名。
  data.value.displayed_name_en
    string    前端展示名英文。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.create_by
    string    创建人。
  data.value.update_by
    string    更新人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "actived": true,
      "description": "数据类型",
      "displayed_name": "数据类型",
      "displayed_name_en": "Data type",
      "fd_name": "dataType",
      "id": "793889740775657472",
      "required": true,
      "searchable": true
    }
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
