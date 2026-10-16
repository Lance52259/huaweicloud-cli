# UpdateHttpReferenceTable

更新引用表

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`PUT /v1/edgesec/configuration/http/reference-table/{{table_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --table_id
    required    string    path    引用表id
  --name
    required    string    body    引用表名称
  --type
    required    string    body    引用表类型，可选值为：url、params、ip、cookie、referer、user-agent、header、response_code、response_header、response_body。
  --values.[N]
    required    array<string>    body    引用表的值
  --description
    optional    string    body    引用表描述，最长128字符
```

## 请求示例

1. 执行 `hcloud EdgeSec UpdateHttpReferenceTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec UpdateHttpReferenceTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value",
    "values": [
      {}
    ]
  },
  "path": {
    "table_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpReferenceTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    引用表描述
  id
    string    引用表id
  name
    string    引用表名称
  producer
    integer    创建来源
  timestamp
    integer    引用表时间戳
  type
    string    引用表类型
  values
    array    引用表的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "string",
  "id": "string",
  "name": "string",
  "producer": 0,
  "timestamp": 0,
  "type": "string",
  "values": [
    "string"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
