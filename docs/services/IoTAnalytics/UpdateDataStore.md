# UpdateDataStore

更新存储

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/data-stores/{{data_store_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_store_id
    required    string    path    存储 ID
  --metrics.[N].description
    optional    string    body    指标描述
  --metrics.[N].name
    optional    string    body    指标名称
  --metrics.[N].type
    optional    string    body    指标值类型
  --metrics.[N].unit
    optional    string    body    指标单位
  --name
    optional    string    body    存储名称
  --properties.[N].description
    optional    string    body    属性描述
  --properties.[N].name
    optional    string    body    属性名称
  --properties.[N].type
    optional    string    body    属性值类型
  --properties.[N].unit
    optional    string    body    属性单位
  --tags.[N].description
    optional    string    body    标签描述
  --tags.[N].name
    optional    string    body    标签名称
```

## 请求示例

1. 执行 `hcloud IoTAnalytics UpdateDataStore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics UpdateDataStore --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metrics": [
      {
        "description": "value",
        "name": "value",
        "type": "value",
        "unit": "value"
      }
    ],
    "name": "value",
    "properties": [
      {
        "description": "value",
        "name": "value",
        "type": "value",
        "unit": "value"
      }
    ],
    "tags": [
      {
        "description": "value",
        "name": "value"
      }
    ]
  },
  "path": {
    "data_store_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics UpdateDataStore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_store_id
    string    存储 ID
  name
    string    存储名称
  group_id
    string    存储 ID
  tags.[N].name
    string    标签名称
  tags.[N].description
    string    标签描述
  metrics.[N].name
    string    指标名称
  metrics.[N].type
    string    指标值类型
  metrics.[N].description
    string    指标描述
  metrics.[N].unit
    string    指标单位
  properties.[N].name
    string    属性名称
  properties.[N].type
    string    属性值类型
  properties.[N].description
    string    属性描述
  properties.[N].unit
    string    属性单位
  created_time
    string    创建时间
  modified_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "string",
  "data_store_id": "string",
  "group_id": "string",
  "metrics": [
    {
      "name": "temperature",
      "type": "double"
    }
  ],
  "modified_time": "string",
  "name": "string",
  "properties": [
    {
      "name": "temperature",
      "type": "double"
    }
  ],
  "tags": [
    [
      {
        "name": "device_id"
      },
      {
        "name": "category"
      }
    ]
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
  "error_code": "IoTA.99000003",
  "error_msg": "未授权"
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
