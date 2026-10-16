# SearchCustomizedFields

查询自定义项（包括表自定义项、属性自定义项、主题自定义项、业务指标自定义项）。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/customized-fields`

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
    required    string    query    自定义项类型。
    枚举值：
      - TABLE: 表自定义项
      - ATTRIBUTE: 属性自定义项
      - SUBJECT: 主题自定义项
      - METRIC: 业务指标自定义项
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio SearchCustomizedFields --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchCustomizedFields --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio SearchCustomizedFields --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    编码，ID字符串。
  data.value.records.[N].name_ch
    string    自定义项中文名称。
  data.value.records.[N].name_en
    string    自定义项英文名称。
  data.value.records.[N].not_null
    boolean    是否必填。
  data.value.records.[N].optional_values
    string    可选值。当可选值有多个时，用分号分隔。
  data.value.records.[N].type
    string    自定义项类型。
    枚举值：
      - TABLE: 表自定义项
      - ATTRIBUTE: 属性自定义项
      - SUBJECT: 主题自定义项
      - METRIC: 业务指标自定义项
  data.value.records.[N].ordinal
    integer    系统排序字段，新建、修改时不需要填写。
  data.value.records.[N].description
    string    自定义项描述。
  data.value.records.[N].create_by
    string    创建人，只读。
  data.value.records.[N].update_by
    string    更新人，只读。
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "records": [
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
      ],
      "total": 0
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
