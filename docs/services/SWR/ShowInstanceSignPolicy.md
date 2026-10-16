# ShowInstanceSignPolicy

获取签名策略详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}`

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
    required    integer    path    策略ID
```

## 请求示例

```bash
hcloud SWR ShowInstanceSignPolicy --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --policy_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    签名策略ID
  name
    string    签名策略名称
  description
    string    签名策略描述
  namespace_id
    integer    命名空间ID
  namespace_name
    string    命名空间名
  trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  creator
    string    创建者
  enabled
    boolean    是否
  scope_rules.[N].tag_selectors.[N].kind
    string    匹配类型，目前只支持doublestar
  scope_rules.[N].tag_selectors.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  scope_rules.[N].tag_selectors.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  scope_rules.[N].tag_selectors.[N].extras
    string    预留字段，镜像签名策略中，对无版本的制品进行签名则传入{"untagged":true}
  scope_rules.[N].scope_selectors.{*}.[N].kind
    string    匹配类型，目前只支持doublestar
  scope_rules.[N].scope_selectors.{*}.[N].decoration
    string    选择器匹配类型,当前支持repoMatches
  scope_rules.[N].scope_selectors.{*}.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  scope_rules.[N].scope_selectors.{*}.[N].extras
    string    预留字段，镜像签名策略中，对无版本的制品进行签名则传入{"untagged":true}
  scope_rules.[N].repo_scope_mode
    string    repository选择方式。可选regular、selection，前端显示需要，api调用时可选regular
  created_at
    string    创建时间
  updated_at
    string    更新时间
  signature_algorithm
    string    加签算法，KMS的密钥算法EC_P256对应着ECDSA_SHA_256，EC_P384对应着ECDSA_SHA_384，SM2对应着SM2DSA_SM3
  signature_key
    string    签名算法key ID
  signature_method
    string    镜像签名方式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-11-19T02:58:54.809Z",
  "creator": "admin",
  "description": "",
  "enabled": true,
  "id": 1,
  "name": "test-abc",
  "namespace_id": 1,
  "scope_rules": [
    {
      "scope_selectors": {
        "repository": [
          {
            "decoration": "repoMatches",
            "kind": "doublestar",
            "pattern": "**"
          }
        ]
      },
      "tag_selectors": [
        {
          "decoration": "matches",
          "kind": "doublestar",
          "pattern": "**"
        }
      ]
    }
  ],
  "trigger": {
    "type": "manual"
  },
  "updated_at": "2020-11-19T02:58:54.809Z"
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
