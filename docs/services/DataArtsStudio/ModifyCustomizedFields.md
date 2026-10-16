# ModifyCustomizedFields

修改自定义项（包括表自定义项、属性自定义项、主题自定义项、业务指标自定义项）。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/design/customized-fields`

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
  --type
    required    string    body    自定义项类型。
    枚举值：
      - TABLE: 表自定义项
      - ATTRIBUTE: 属性自定义项
      - SUBJECT: 主题自定义项
      - METRIC: 业务指标自定义项
  --fields.[N].create_by
    optional    string    body    创建人，只读。
  --fields.[N].create_time
    optional    string    body    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --fields.[N].description
    optional    string    body    自定义项描述。
  --fields.[N].id
    optional    string    body    编码，ID字符串。
  --fields.[N].name_ch
    optional    string    body    自定义项中文名称。
  --fields.[N].name_en
    optional    string    body    自定义项英文名称。
  --fields.[N].not_null
    optional    boolean    body    是否必填。
  --fields.[N].optional_values
    optional    string    body    可选值。当可选值有多个时，用分号分隔。
  --fields.[N].ordinal
    optional    integer    body    系统排序字段，新建、修改时不需要填写。
  --fields.[N].type
    optional    string    body    自定义项类型。
    枚举值：
      - TABLE: 表自定义项
      - ATTRIBUTE: 属性自定义项
      - SUBJECT: 主题自定义项
      - METRIC: 业务指标自定义项
  --fields.[N].update_by
    optional    string    body    更新人，只读。
  --fields.[N].update_time
    optional    string    body    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ModifyCustomizedFields --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ModifyCustomizedFields --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "fields": [
      {
        "create_by": "value",
        "create_time": "value",
        "description": "value",
        "id": "value",
        "name_ch": "value",
        "name_en": "value",
        "not_null": true,
        "optional_values": "value",
        "ordinal": 1,
        "type": "value",
        "update_by": "value",
        "update_time": "value"
      }
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ModifyCustomizedFields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.[N].id
    string    编码，ID字符串。
  data.value.[N].name_ch
    string    自定义项中文名称。
  data.value.[N].name_en
    string    自定义项英文名称。
  data.value.[N].not_null
    boolean    是否必填。
  data.value.[N].optional_values
    string    可选值。当可选值有多个时，用分号分隔。
  data.value.[N].type
    string    自定义项类型。
    枚举值：
      - TABLE: 表自定义项
      - ATTRIBUTE: 属性自定义项
      - SUBJECT: 主题自定义项
      - METRIC: 业务指标自定义项
  data.value.[N].ordinal
    integer    系统排序字段，新建、修改时不需要填写。
  data.value.[N].description
    string    自定义项描述。
  data.value.[N].create_by
    string    创建人，只读。
  data.value.[N].update_by
    string    更新人，只读。
  data.value.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": [
      {
        "create_by": "string",
        "create_time": "string",
        "description": "string",
        "id": "string",
        "name_ch": "string",
        "name_en": "string",
        "not_null": true,
        "optional_values": "string",
        "ordinal": 0,
        "type": "TABLE",
        "update_by": "string",
        "update_time": "string"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
