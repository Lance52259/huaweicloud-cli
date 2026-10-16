# ListRelations

通过关系名称(支持模糊查询)、创建人、开始时间、结束时间等分页查找关系信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/relation`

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
  --begin_time
    optional    string    query    时间过滤左边界，与end_time一起使用，只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --create_by
    optional    string    query    按创建者查询。
  --end_time
    optional    string    query    时间过滤右边界，与begin_time一起使用只支持时间范围过滤，单边过滤无效。格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --name
    optional    string    query    按名称或编码模糊查询。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListRelations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListRelations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "create_by": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListRelations --cli-profile=profileName --cli-jsonInput=request.json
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
  data.value.records.[N].source_table_id
    string    源表ID，ID字符串。
  data.value.records.[N].target_table_id
    string    目标表ID，ID字符串。
  data.value.records.[N].name
    string    关系名称。
  data.value.records.[N].source_table_name
    string    源表名称。
  data.value.records.[N].target_table_name
    string    目的表名称。
  data.value.records.[N].role
    string    角色。
  data.value.records.[N].tenant_id
    string    租户ID。
  data.value.records.[N].source_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.records.[N].target_type
    string    关系类型，只读。
    枚举值：
      - ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中有且只有一条数据与之对应。
      - ZERO_OR_ONE: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中最多有一条数据与之对应。
      - ZERO_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中可能有多条数据与之对应。
      - ONE_OR_N: 表示每条子（父）逻辑实体数据在父（子）逻辑实体中至少有一条数据与之对应。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].update_by
    string    更新人。
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].mappings.[N].id
    string    编码，ID字符串。
  data.value.records.[N].mappings.[N].relation_id
    string    关系ID，ID字符串。
  data.value.records.[N].mappings.[N].source_field_id
    string    源字段ID，ID字符串。
  data.value.records.[N].mappings.[N].target_field_id
    string    目标字段ID，ID字符串。
  data.value.records.[N].mappings.[N].source_field_name
    string    源表名称。
  data.value.records.[N].mappings.[N].target_field_name
    string    目的表名称。
  data.value.records.[N].mappings.[N].create_by
    string    创建人。
  data.value.records.[N].mappings.[N].update_by
    string    更新人。
  data.value.records.[N].mappings.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].mappings.[N].update_time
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
          "id": "string",
          "mappings": [
            {
              "create_by": "string",
              "create_time": "string",
              "id": "string",
              "relation_id": "string",
              "source_field_id": "string",
              "source_field_name": "string",
              "target_field_id": "string",
              "target_field_name": "string",
              "update_by": "string",
              "update_time": "string"
            }
          ],
          "name": "string",
          "role": "string",
          "source_table_id": "string",
          "source_table_name": "string",
          "source_type": "ONE",
          "target_table_id": "string",
          "target_table_name": "string",
          "target_type": "ONE",
          "tenant_id": "string",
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
