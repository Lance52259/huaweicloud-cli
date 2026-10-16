# ShowStandardTemplate

查询当前工作空间下的数据标准模板。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/standards/templates`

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
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowStandardTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowStandardTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ShowStandardTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.allFields.[N].fd_name
    string    属性名称。
  data.value.allFields.[N].fd_name_en
    string    属性英文名称。
  data.value.allFields.[N].description
    string    属性描述。
  data.value.allFields.[N].descriptionEn
    string    属性英文描述。
  data.value.allFields.[N].label
    string    属性标签。
  data.value.allFields.[N].disabled
    boolean    是否禁用。
  data.value.allFields.[N].id
    string    数据标准ID，ID字符串。
  data.value.allFields.[N].actived
    boolean    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  data.value.allFields.[N].required
    boolean    是否必填。true：必填，false：非必填。
  data.value.allFields.[N].searchable
    boolean    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  data.value.allFields.[N].optional_values
    string    允许值。
  data.value.allFields.[N].field_type
    integer    字段类型，0表示系统字段， 1表示自定义字段。
  data.value.allFields.[N].displayed_name
    string    前端展示名。
  data.value.allFields.[N].displayed_name_en
    string    前端展示名英文。
  data.value.allFields.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.allFields.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.allFields.[N].create_by
    string    创建人。
  data.value.allFields.[N].update_by
    string    更新人。
  data.value.optional.[N].fd_name
    string    属性名称。
  data.value.optional.[N].fd_name_en
    string    属性英文名称。
  data.value.optional.[N].description
    string    属性描述。
  data.value.optional.[N].descriptionEn
    string    属性英文描述。
  data.value.optional.[N].label
    string    属性标签。
  data.value.optional.[N].disabled
    boolean    是否禁用。
  data.value.optional.[N].id
    string    数据标准ID，ID字符串。
  data.value.optional.[N].actived
    boolean    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  data.value.optional.[N].required
    boolean    是否必填。true：必填，false：非必填。
  data.value.optional.[N].searchable
    boolean    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  data.value.optional.[N].optional_values
    string    允许值。
  data.value.optional.[N].field_type
    integer    字段类型，0表示系统字段， 1表示自定义字段。
  data.value.optional.[N].displayed_name
    string    前端展示名。
  data.value.optional.[N].displayed_name_en
    string    前端展示名英文。
  data.value.optional.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.optional.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.optional.[N].create_by
    string    创建人。
  data.value.optional.[N].update_by
    string    更新人。
  data.value.system_default.[N].fd_name
    string    属性名称。
  data.value.system_default.[N].fd_name_en
    string    属性英文名称。
  data.value.system_default.[N].description
    string    属性描述。
  data.value.system_default.[N].descriptionEn
    string    属性英文描述。
  data.value.system_default.[N].label
    string    属性标签。
  data.value.system_default.[N].disabled
    boolean    是否禁用。
  data.value.system_default.[N].id
    string    数据标准ID，ID字符串。
  data.value.system_default.[N].actived
    boolean    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  data.value.system_default.[N].required
    boolean    是否必填。true：必填，false：非必填。
  data.value.system_default.[N].searchable
    boolean    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  data.value.system_default.[N].optional_values
    string    允许值。
  data.value.system_default.[N].field_type
    integer    字段类型，0表示系统字段， 1表示自定义字段。
  data.value.system_default.[N].displayed_name
    string    前端展示名。
  data.value.system_default.[N].displayed_name_en
    string    前端展示名英文。
  data.value.system_default.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.system_default.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.system_default.[N].create_by
    string    创建人。
  data.value.system_default.[N].update_by
    string    更新人。
  data.value.custom.[N].fd_name
    string    属性名称。
  data.value.custom.[N].fd_name_en
    string    属性英文名称。
  data.value.custom.[N].description
    string    属性描述。
  data.value.custom.[N].descriptionEn
    string    属性英文描述。
  data.value.custom.[N].label
    string    属性标签。
  data.value.custom.[N].disabled
    boolean    是否禁用。
  data.value.custom.[N].id
    string    数据标准ID，ID字符串。
  data.value.custom.[N].actived
    boolean    是否显示，系统默认项必然显示不允许修改。true表示使用数据标准时体现（增改查的时候可以操作该属性），false表示使用数据标准时不体现。
  data.value.custom.[N].required
    boolean    是否必填。true：必填，false：非必填。
  data.value.custom.[N].searchable
    boolean    是否可搜索。true表示在数据标准列表页面可搜索，false表示在数据标准列表页面不可搜索。
  data.value.custom.[N].optional_values
    string    允许值。
  data.value.custom.[N].field_type
    integer    字段类型，0表示系统字段， 1表示自定义字段。
  data.value.custom.[N].displayed_name
    string    前端展示名。
  data.value.custom.[N].displayed_name_en
    string    前端展示名英文。
  data.value.custom.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.custom.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.custom.[N].create_by
    string    创建人。
  data.value.custom.[N].update_by
    string    更新人。
  data.value.hasTemplate
    boolean    是否使用模板
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "allFields": [
        {
          "actived": true,
          "description": "数据类型",
          "displayed_name": "数据类型",
          "displayed_name_en": "Data type",
          "fd_name": "dataType",
          "id": "793889740775657472",
          "required": true,
          "searchable": true
        }
      ],
      "custom": [
        {
          "actived": true,
          "description": "数据类型",
          "displayed_name": "数据类型",
          "displayed_name_en": "Data type",
          "fd_name": "dataType",
          "id": "793889740775657472",
          "required": true,
          "searchable": true
        }
      ],
      "hasTemplate": true,
      "optional": [
        {
          "actived": true,
          "description": "数据类型",
          "displayed_name": "数据类型",
          "displayed_name_en": "Data type",
          "fd_name": "dataType",
          "id": "793889740775657472",
          "required": true,
          "searchable": true
        }
      ],
      "system_default": [
        {
          "actived": true,
          "description": "数据类型",
          "displayed_name": "数据类型",
          "displayed_name_en": "Data type",
          "fd_name": "dataType",
          "id": "793889740775657472",
          "required": true,
          "searchable": true
        }
      ]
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
