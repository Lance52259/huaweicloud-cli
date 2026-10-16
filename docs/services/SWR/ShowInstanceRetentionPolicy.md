# ShowInstanceRetentionPolicy

获取老化策略详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}`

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
    required    integer    path    老化策略ID
```

## 请求示例

```bash
hcloud SWR ShowInstanceRetentionPolicy --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --policy_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    老化策略ID
  algorithm
    string    算法
  rules.[N].id
    integer    镜像老化策略ID
  rules.[N].priority
    integer    预留字段，目前只支持0
  rules.[N].disabled
    boolean    是否关闭此条规则
  rules.[N].action
    string    预留字段，目前只支持retain
  rules.[N].template
    string    规则模板类型，值为：latestPulledN，latestPushedK，nDaysSinceLastPush，nDaysSinceLastPull
  rules.[N].params.{*}
    object    保留方式的参数，配套template使用，可参考请求示例
  rules.[N].tag_selectors.[N].kind
    string    匹配类型，目前只支持doublestar
  rules.[N].tag_selectors.[N].decoration
    string    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  rules.[N].tag_selectors.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  rules.[N].tag_selectors.[N].extras
    string    预留字段
  rules.[N].scope_selectors.{*}.[N].kind
    string    匹配类型，目前只支持doublestar
  rules.[N].scope_selectors.{*}.[N].decoration
    string    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  rules.[N].scope_selectors.{*}.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  rules.[N].scope_selectors.{*}.[N].extras
    string    预留字段
  rules.[N].repo_scope_mode
    string    repo选择模式，前端使用，可选regular、selection
  trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  enabled
    boolean    是否开启策略
  name
    string    策略名称
  namespace_id
    integer    命名空间ID
  namespace_name
    string    命名空间名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm": "or",
  "enabled": true,
  "id": 36,
  "name": "test-create",
  "namespace_id": 95,
  "namespace_name": "ccc",
  "rules": [
    {
      "action": "retain",
      "disabled": false,
      "id": 0,
      "params": {
        "latestPushedK": 5
      },
      "priority": 0,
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
      "template": "latestPushedK"
    }
  ],
  "trigger": {
    "trigger_settings": {
      "cron": "0 5 5 * * ?"
    },
    "type": "scheduled"
  }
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
