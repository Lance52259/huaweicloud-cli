# ListGroups

查询存储组列表

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-store-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    存储组 ID
  --limit
    optional    integer    query    返回条数限制
  --name
    optional    string    query    存储组名称
  --offset
    optional    integer    query    页码
  --type
    optional    string    query    存储类型，有资产存储(取值:AssetStorage)、设备存储(取值:DeviceStorage)两种类型
  --unit
    optional    string    query    存储用量单位
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value",
    "unit": "value"
  }
}
```

```bash
hcloud IoTAnalytics ListGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].group_id
    string    存储组 ID
  groups.[N].name
    string    存储组名称
  groups.[N].description
    string    描述
  groups.[N].warm_data_usage
    integer    温数据存储用量
  groups.[N].data_store_count
    integer    此存储组下存储实例的个数
  groups.[N].cold_data_usage
    integer    冷数据存储用量
  groups.[N].warm_data_retention_policy
    string    温数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
  groups.[N].cold_data_retention_policy
    string    冷数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
  groups.[N].created_time
    string    创建时间
  groups.[N].modified_time
    string    修改时间
  groups.[N].type
    string    存储类型，有资产存储(取值:AssetStorage)、设备存储(取值:DeviceStorage)两种类型
  count
    integer    返回的 data-store-group 数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "groups": [
    {
      "cold_data_retention_policy": "string",
      "cold_data_usage": 0,
      "created_time": "string",
      "data_store_count": 0,
      "description": "string",
      "group_id": "string",
      "modified_time": "string",
      "name": "string",
      "type": "string",
      "warm_data_retention_policy": "string",
      "warm_data_usage": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
