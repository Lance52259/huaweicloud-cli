# ListTagValues

查询标签的值列表

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/data-stores/{{data_store_id}}/tags/{{tag_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data_store_id
    required    string    path    存储ID
  --tag_name
    required    string    path    tag 名称
  --filters
    optional    string    query    查询标签的值的过滤条件，例如: {"deviceCategory": "class1"}，注意特殊字符需要 urlencode
  --limit
    optional    integer    query    返回的元素列表大小限制,默认为 100
  --offset
    optional    integer    query    查询起始元素的偏移
```

## 请求示例

1. 执行 `hcloud IoTAnalytics ListTagValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics ListTagValues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "data_store_id": "value",
    "project_id": "value",
    "tag_name": "value"
  },
  "query": {
    "filters": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud IoTAnalytics ListTagValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tag_name
    string    标签的名称
  tag_values.[N]
    array<string>    标签的值列表
  count
    integer    当前列表元素总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "tag_name": "deviceId",
  "tag_values": [
    "tag_value_1",
    "tag_value_2",
    "tag_value_3"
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
