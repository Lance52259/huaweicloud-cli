# ListInstanceWebhooks

获取触发器列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/webhook/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --name
    optional    string    query    策略名称，模糊查询
  --namespace_id
    optional    integer    query    所属命名空间ID
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    排序字段，支持created_at、updated_at、name，默认为created_at
  --order_type
    optional    string    query    排序方式，支持desc、asc，默认desc;order_type需要与order_column配合使用
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceWebhooks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceWebhooks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "namespace_id": 1,
    "offset": 1,
    "order_column": "value",
    "order_type": "value"
  }
}
```

```bash
hcloud SWR ListInstanceWebhooks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].id
    integer    触发器ID
  policies.[N].name
    string    触发器名称
  policies.[N].description
    string    触发器描述
  policies.[N].targets.[N].type
    string    触发类型，可选http
  policies.[N].targets.[N].address
    string    触发地址，不可修改
  policies.[N].targets.[N].auth_header
    string    请求头，格式为key1:value1;key2:value2
  policies.[N].targets.[N].skip_cert_verify
    boolean    是否跳过证书认证
  policies.[N].targets.[N].address_type
    string    触发地址类型，可选internal(内网)，internet(公网)。internal必须为内网ip形式。
  policies.[N].event_types.[N]
    array<string>    事件类型
  policies.[N].enabled
    boolean    是否启用，可选true或false
  policies.[N].namespace_id
    integer    命名空间ID
  policies.[N].namespace_name
    string    命名空间名
  policies.[N].creator
    string    创建者
  policies.[N].created_at
    string    创建时间
  policies.[N].updated_at
    string    更新时间
  policies.[N].scope_rules.[N].tag_selectors.[N].kind
    string    匹配类型，目前只支持doublestar
  policies.[N].scope_rules.[N].tag_selectors.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  policies.[N].scope_rules.[N].tag_selectors.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  policies.[N].scope_rules.[N].tag_selectors.[N].extras
    string    预留字段
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].kind
    string    匹配类型，目前只支持doublestar
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  policies.[N].scope_rules.[N].scope_selectors.{*}.[N].extras
    string    预留字段
  policies.[N].scope_rules.[N].repo_scope_mode
    string    repository选择方式。可选regular、selection，前端显示需要，api调用时可选regular
  total
    integer    触发器总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "created_at": "2021-02-18T12:05:36.218939Z ",
      "creator": "admin",
      "description": "",
      "enabled": true,
      "event_types": [
        "DELETE_ARTIFACT"
      ],
      "id": 39,
      "name": "te3st123",
      "namespace_id": 1,
      "namespace_name": "library",
      "scope_rules": [
        {
          "repo_scope_mode": "regular",
          "scope_selectors": {
            "repository": [
              {
                "decoration": "repoMatches",
                "extras": "",
                "kind": "doublestar",
                "pattern": "**"
              }
            ]
          },
          "tag_selectors": [
            {
              "decoration": "matches",
              "extras": "",
              "kind": "doublestar",
              "pattern": "**"
            }
          ]
        }
      ],
      "targets": [
        {
          "address": "https://baidu.com",
          "address_type": "internet",
          "auth_header": "key:value",
          "skip_cert_verify": false,
          "type": "http"
        }
      ],
      "updated_at": "2021-02-18T12:05:36.218939Z"
    }
  ],
  "total": 1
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
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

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
