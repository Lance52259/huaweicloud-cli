# UpdateInstanceRetentionPolicy

修改老化策略

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}`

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
  --algorithm
    required    string    body    算法，目前只支持or
  --enabled
    required    boolean    body    是否启用或者关闭所有retentionRules
  --name
    required    string    body    策略名称，由字母、汉字、数字、下划线（_）、中划线 (-)组成，1-256个字符。
  --rules.[N].action
    required    string    body    预留字段，目前只支持retain
  --rules.[N].params.{*}
    required    object    body    保留方式的参数，配套template使用，可参考请求示例
  --rules.[N].priority
    required    integer    body    优先级，预留字段，默认为0
  --rules.[N].repo_scope_mode
    required    string    body    repo选择模式，前端使用，可选regular、selection
  --rules.[N].scope_selectors.{*}.[N].decoration
    required    string    body    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  --rules.[N].scope_selectors.{*}.[N].kind
    required    string    body    匹配类型，目前只支持doublestar
  --rules.[N].scope_selectors.{*}.[N].pattern
    required    string    body    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  --rules.[N].tag_selectors.[N].decoration
    required    string    body    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  --rules.[N].tag_selectors.[N].kind
    required    string    body    匹配类型，目前只支持doublestar
  --rules.[N].tag_selectors.[N].pattern
    required    string    body    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  --rules.[N].template
    required    string    body    规则模板类型，值为：latestPulledN，latestPushedK，nDaysSinceLastPush，nDaysSinceLastPull
  --trigger.type
    required    string    body    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  --rules.[N].disabled
    optional    boolean    body    是否关闭此条规则
  --rules.[N].scope_selectors.{*}.[N].extras
    optional    string    body    预留字段
  --rules.[N].tag_selectors.[N].extras
    optional    string    body    预留字段
  --trigger.trigger_settings.cron
    optional    string    body    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
```

## 请求示例

1. 执行 `hcloud SWR UpdateInstanceRetentionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInstanceRetentionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "algorithm": "value",
    "enabled": true,
    "name": "value",
    "rules": [
      {
        "action": "value",
        "disabled": true,
        "params": {
          "{*}": "value"
        },
        "priority": 1,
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
        ],
        "template": "value"
      }
    ],
    "trigger": {
      "trigger_settings": {
        "cron": "value"
      },
      "type": "value"
    }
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
hcloud SWR UpdateInstanceRetentionPolicy --cli-profile=profileName --cli-jsonInput=request.json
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
