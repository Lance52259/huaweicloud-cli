# ListHistory

根据标签查询设备历史值

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data-stores/{{data_store_id}}/property-values/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_store_id
    required    string    path    存储ID
  --property_names.[N]
    required    array<string>    body    查询的属性列表
  --tags.{*}
    required    string    body    对property按指定tags标签进行过滤查询，填入设备标签与标签值，不可为空，例如 {"deviceId": "id0001"}
  --time_span.from
    required    string    body    起始时间
  --time_span.to
    required    string    body    结束时间
  --limit
    optional    integer    body    返回值个数限制
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "property_names": [
      {}
    ],
    "tags": {
      "{*}": "value"
    },
    "time_span": {
      "from": "value",
      "to": "value"
    }
  },
  "path": {
    "data_store_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics ListHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  timestamps.[N]
    array<string>    时间序列
  properties.[N].property_name
    string    属性名称
  properties.[N].values.[N]
    array<object>    属性值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "properties": [
    {
      "property_name": "prop_1",
      "values": [
        1,
        2
      ]
    }
  ],
  "timestamps": [
    "2021-01-08T02:03:42.000Z",
    "2021-01-08T02:03:41.907Z"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IoTA.99000010",
  "error_msg": "参数错误"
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
  "error_code": "IoTA.99000007",
  "error_msg": "未开通数据分析服务"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IoTA.99999999",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
