# UpdateGroup

更新存储组

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/data-store-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    存储组 ID
  --cold_data_retention_policy
    optional    string    body    冷数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
  --description
    optional    string    body    描述
  --name
    optional    string    body    存储组名称
  --warm_data_retention_policy
    optional    string    body    温数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
```

## 请求示例

1. 执行 `hcloud IoTAnalytics UpdateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics UpdateGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cold_data_retention_policy": "value",
    "description": "value",
    "name": "value",
    "warm_data_retention_policy": "value"
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics UpdateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    存储组 ID
  name
    string    存储组名称
  description
    string    描述
  warm_data_usage
    integer    温数据存储用量
  data_store_count
    integer    此存储组下存储实例的个数
  cold_data_usage
    integer    冷数据存储用量
  warm_data_retention_policy
    string    温数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
  cold_data_retention_policy
    string    冷数据老化策略，单位只支持d（天），且只支持整数，如365天则可配置为“365d”，如“365h”或“360.5d”等均不被支持
  created_time
    string    创建时间
  modified_time
    string    修改时间
  type
    string    存储类型，有资产存储(取值:AssetStorage)、设备存储(取值:DeviceStorage)两种类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 409）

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
