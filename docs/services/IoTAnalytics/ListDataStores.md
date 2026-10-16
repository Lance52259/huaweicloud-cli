# ListDataStores

查询存储列表

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-stores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_store_id
    optional    string    query    存储 ID
  --group_id
    optional    string    query    存储组 ID
  --limit
    optional    integer    query    返回条数限制
  --name
    optional    string    query    存储名称
  --offset
    optional    integer    query    页码
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListDataStores --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListDataStores --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "data_store_id": "value",
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTAnalytics ListDataStores --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_stores.[N].data_store_id
    string    存储 ID
  data_stores.[N].name
    string    存储名称
  data_stores.[N].group_id
    string    存储 ID
  data_stores.[N].tags.[N].name
    string    标签名称
  data_stores.[N].tags.[N].description
    string    标签描述
  data_stores.[N].metrics.[N].name
    string    指标名称
  data_stores.[N].metrics.[N].type
    string    指标值类型
  data_stores.[N].metrics.[N].description
    string    指标描述
  data_stores.[N].metrics.[N].unit
    string    指标单位
  data_stores.[N].properties.[N].name
    string    属性名称
  data_stores.[N].properties.[N].type
    string    属性值类型
  data_stores.[N].properties.[N].description
    string    属性描述
  data_stores.[N].properties.[N].unit
    string    属性单位
  data_stores.[N].created_time
    string    创建时间
  data_stores.[N].modified_time
    string    更新时间
  count
    integer    返回的 data-store 数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data_stores": [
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
