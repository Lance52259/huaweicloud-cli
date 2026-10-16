# ListWorkspaces

获取当前空间下的全部模型信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/workspaces`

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
  --dw_type
    optional    string    query    数据连接类型
  --limit
    optional    integer    query    每页查询条数，即查询Y条数据。默认值50，取值范围[1,100]。
  --offset
    optional    integer    query    查询起始坐标，即跳过X条数据，仅支持0或limit的整数倍，不满足则向下取整，默认值0。
  --workspace_type
    optional    string    query    模型工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListWorkspaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListWorkspaces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dw_type": "value",
    "limit": 1,
    "offset": 1,
    "workspace_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.total
    integer    总量。
  data.value.records.[N].id
    string    编号，ID字符串。
  data.value.records.[N].name
    string    工作区名字。
  data.value.records.[N].description
    string    描述。
  data.value.records.[N].is_physical
    boolean    是否为物理表。
  data.value.records.[N].frequent
    boolean    是否为常用。
  data.value.records.[N].top
    boolean    分层治理。
  data.value.records.[N].level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.records.[N].dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.records.[N].create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.records.[N].create_by
    string    创建人。
  data.value.records.[N].update_by
    string    更新人。
  data.value.records.[N].type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.records.[N].biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.records.[N].databases.[N]
    array<string>    数据库名称数组。
  data.value.records.[N].table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
      "records": [
        {
          "biz_catalog_ids": null,
          "create_by": "ei_dgc",
          "create_time": "2022-03-16T15:06:59.333+08:00",
          "databases": null,
          "description": "this is an example.",
          "dw_type": "UNSPECIFIED",
          "frequent": false,
          "id": "953670725619867648",
          "is_physical": false,
          "level": null,
          "name": "test",
          "top": true,
          "type": "THIRD_NF",
          "update_by": "ei_dgc",
          "update_time": "2022-03-16T15:06:59.333+08:00"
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
