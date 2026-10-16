# ListStoredQueries

列举所有高级查询

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/stored-queries`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --name
    optional    string    query    ResourceQL 名字
```

## 请求示例

1. 执行 `hcloud Config ListStoredQueries --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListStoredQueries --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value"
  }
}
```

```bash
hcloud Config ListStoredQueries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
  value
    array    高级查询列表
  value.created
    string    ResourceQL 创建时间
  value.description
    string    ResourceQL 描述
  value.expression
    string    ResourceQL 表达式
  value.id
    string    ResourceQL ID
  value.name
    string    ResourceQL 名字
  value.type
    string    自定义查询类型，枚举值为“account”和“aggregator”。若取值为“account”，表示单帐号的自定义查询语句；若取值为“aggregator”，表示聚合器的自定义查询语句。默认值为“account”。
  value.updated
    string    ResourceQL 更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "value": [
    {
      "created": "string",
      "description": "string",
      "expression": "string",
      "id": "string",
      "name": "string",
      "type": "account",
      "updated": "string"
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
