# ShowWorkspaceDetailById

查询物理模型或逻辑模型的工作区空间详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/workspaces/{{model_id}}`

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
  --model_id
    required    string    path    所属关系建模的模型ID，ID字符串。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowWorkspaceDetailById --cli-profile=profileName --project_id=value --workspace=value --model_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value.id
    string    编号，ID字符串。
  data.value.name
    string    工作区名字。
  data.value.description
    string    描述。
  data.value.is_physical
    boolean    是否为物理表。
  data.value.frequent
    boolean    是否为常用。
  data.value.top
    boolean    分层治理。
  data.value.level
    string    数据治理分层。
    枚举值：
      - SDI: 贴源数据层
      - DWI: 数据整合层
      - DWR: 数据报告层
      - DM:  数据集市层
  data.value.dw_type
    string    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  data.value.create_time
    string    创建时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.update_time
    string    更新时间，只读，格式遵循RFC3339，精确到秒，UTC时区，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z。
  data.value.create_by
    string    创建人。
  data.value.update_by
    string    更新人。
  data.value.type
    string    工作区类型枚举。
    枚举值：
      - THIRD_NF: 关系建模
      - DIMENSION: 维度建模
  data.value.biz_catalog_ids
    string    关联的业务分层的ID列表 {"l1Ids":[],"l2Ids":[],"l3Ids":[]}。
  data.value.databases.[N]
    array<string>    数据库名称数组。
  data.value.table_model_prefix
    string    模型校验前缀，长度不超过100，数字字母下划线组成，字母开头
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": {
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
