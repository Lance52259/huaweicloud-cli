# UpdateInstanceWebhook

修改触发器

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/webhook/policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --policy_id
    required    integer    path    触发器ID
  --enabled
    required    boolean    body    是否启用
  --name
    required    string    body    触发器名称，由字母、汉字、数字、下划线（_）、中划线 (-)组成，1-256个字符。
  --scope_rules.[N].repo_scope_mode
    required    string    body    repository选择方式。可选regular、selection，前端显示需要，api调用时可选regular
  --scope_rules.[N].scope_selectors.{*}.[N].decoration
    required    string    body    选择器匹配类型,当前支持repoMatches
  --scope_rules.[N].scope_selectors.{*}.[N].kind
    required    string    body    匹配类型，目前只支持doublestar
  --scope_rules.[N].scope_selectors.{*}.[N].pattern
    required    string    body    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  --scope_rules.[N].tag_selectors.[N].decoration
    required    string    body    选择器匹配类型,当前支持repoMatches
  --scope_rules.[N].tag_selectors.[N].kind
    required    string    body    匹配类型，目前只支持doublestar
  --scope_rules.[N].tag_selectors.[N].pattern
    required    string    body    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  --targets.[N].address
    required    string    body    触发地址，不可修改
  --targets.[N].address_type
    required    string    body    触发地址类型，可选internal(内网)，internet(公网)。internal必须为内网ip形式。
  --targets.[N].type
    required    string    body    触发类型，可选http
  --description
    optional    string    body    触发器描述
  --event_types.[N]
    optional    array<string>    body    触发器触发条件，当前支持PUSH_ARTIFACT
  --scope_rules.[N].scope_selectors.{*}.[N].extras
    optional    string    body    预留字段
  --scope_rules.[N].tag_selectors.[N].extras
    optional    string    body    预留字段
  --targets.[N].auth_header
    optional    string    body    请求头，格式为key1:value1;key2:value2
  --targets.[N].skip_cert_verify
    optional    boolean    body    是否跳过证书认证
```

## 请求示例

1. 执行 `hcloud SWR UpdateInstanceWebhook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInstanceWebhook --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enabled": true,
    "event_types": [
      {}
    ],
    "name": "value",
    "scope_rules": [
      {
        "repo_scope_mode": "value",
        "scope_selectors": {
          "{*}": [
            {
              "decoration": "value",
              "extras": "value",
              "kind": "value",
              "pattern": "value"
            }
          ]
        },
        "tag_selectors": [
          {
            "decoration": "value",
            "extras": "value",
            "kind": "value",
            "pattern": "value"
          }
        ]
      }
    ],
    "targets": [
      {
        "address": "value",
        "address_type": "value",
        "auth_header": "value",
        "skip_cert_verify": true,
        "type": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInstanceWebhook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
