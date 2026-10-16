# BatchCreateDesignTableModelsFromLogic

转换逻辑模型为物理模型，转换成功则显示转换后的目标模型信息。
异常：目标模型信息的“id”等属性为null时，则需要调用《获取操作结果》接口查看具体报错信息：GET https://{endpoint}/v1/{project_id}/design/operation-results?operation_type=TRANSFORM_LOGIC_MODEL&operation_id={model_id}，其中{model_id}为本接口的路径参数。
约束与限制：
  1、target_model_id与target_model_name不对应时，target_model_id优先级高于target_model_name。
  2、target_model_id与dw_type不对应时，会找不到模型，提示：模型不存在。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/design/workspaces/{{model_id}}/transform`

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
  --dw_type
    required    string    body    数据连接类型，对应表所在的数仓类型，取值可以为DLI、DWS、MRS_HIVE、POSTGRESQL、MRS_SPARK、CLICKHOUSE、MYSQL、ORACLE和DORIS等。
  --target_model_name
    required    string    body    工作区名字。
  --connection_id
    optional    string    body    转化后物理表所属的数据连接ID。
  --database
    optional    string    body    转化后物理表所属的数据库。
  --description
    optional    string    body    描述。
  --ids.[N]
    optional    array<string>    body    需要物化的逻辑实体的ID列表，ID字符串。
  --queue
    optional    string    body    转化后物理表所属的队列（仅DLI）。
  --schema
    optional    string    body    转化后物理表所属的schema（仅DWS和PostgreSQL）。
  --target_model_id
    optional    string    body    所属关系建模的模型ID，ID字符串。
  --update_exist_tables
    optional    boolean    body    是否更新已有表。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connection_id": "value",
    "database": "value",
    "description": "value",
    "dw_type": "value",
    "ids": [
      {}
    ],
    "queue": "value",
    "schema": "value",
    "target_model_id": "value",
    "target_model_name": "value",
    "update_exist_tables": true
  },
  "path": {
    "model_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchCreateDesignTableModelsFromLogic --cli-profile=profileName --cli-jsonInput=request.json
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
