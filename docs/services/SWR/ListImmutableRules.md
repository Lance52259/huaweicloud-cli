# ListImmutableRules

获取不可变Tag策略列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/immutabletagrules`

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
  --namespace_id
    optional    integer    query    所属命名空间ID
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. 执行 `hcloud SWR ListImmutableRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListImmutableRules --skeleton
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
    "namespace_id": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListImmutableRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  immutable_rules.[N].id
    integer    不可变策略ID
  immutable_rules.[N].namespace_id
    integer    命名空间ID
  immutable_rules.[N].namespace_name
    string    命名空间名称
  immutable_rules.[N].priority
    integer    优先级，保留字段
  immutable_rules.[N].disabled
    boolean    不可变策略是否生效
  immutable_rules.[N].action
    string    预留字段，仅支持填immutable
  immutable_rules.[N].template
    string    预留字段，仅支持填immutable_template
  immutable_rules.[N].tag_selectors.[N].kind
    string    匹配类型，目前只支持doublestar
  immutable_rules.[N].tag_selectors.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  immutable_rules.[N].tag_selectors.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  immutable_rules.[N].tag_selectors.[N].extras
    string    预留字段
  immutable_rules.[N].scope_selectors.{*}.[N].kind
    string    匹配类型，目前只支持doublestar
  immutable_rules.[N].scope_selectors.{*}.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  immutable_rules.[N].scope_selectors.{*}.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  immutable_rules.[N].scope_selectors.{*}.[N].extras
    string    预留字段
  total
    integer    策略总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "immutable_rules": [
    {
      "action": "immutable",
      "disabled": false,
      "id": 1,
      "namespace_id": 1,
      "namespace_name": "test",
      "priority": "0",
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
      ],
      "template": "immutable_template"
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
