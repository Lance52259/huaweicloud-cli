# ListInstanceRetentionPolicies

获取老化策略列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/retention/policies`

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
    optional    string    query    老化策略名称
  --namespace_id
    optional    integer    query    所属命名空间ID
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceRetentionPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceRetentionPolicies --skeleton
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
    "offset": 1
  }
}
```

```bash
hcloud SWR ListInstanceRetentionPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    策略总数
  retentions.[N].id
    integer    老化策略ID
  retentions.[N].algorithm
    string    算法
  retentions.[N].rules.[N].id
    integer    镜像老化策略ID
  retentions.[N].rules.[N].priority
    integer    预留字段，目前只支持0
  retentions.[N].rules.[N].disabled
    boolean    是否关闭此条规则
  retentions.[N].rules.[N].action
    string    预留字段，目前只支持retain
  retentions.[N].rules.[N].template
    string    规则模板类型，值为：latestPulledN，latestPushedK，nDaysSinceLastPush，nDaysSinceLastPull
  retentions.[N].rules.[N].params.{*}
    object    保留方式的参数，配套template使用，可参考请求示例
  retentions.[N].rules.[N].tag_selectors.[N].kind
    string    匹配类型，目前只支持doublestar
  retentions.[N].rules.[N].tag_selectors.[N].decoration
    string    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  retentions.[N].rules.[N].tag_selectors.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  retentions.[N].rules.[N].tag_selectors.[N].extras
    string    预留字段
  retentions.[N].rules.[N].scope_selectors.{*}.[N].kind
    string    匹配类型，目前只支持doublestar
  retentions.[N].rules.[N].scope_selectors.{*}.[N].decoration
    string    选择器匹配类型 制品仓库选择器可选repoMatches，repoMatches制品版本可选matches，excludes
  retentions.[N].rules.[N].scope_selectors.{*}.[N].pattern
    string    选择器匹配样式，最大长度512。支持正则表达式，正则表达式规则可填写如 nginx-* ，{repo1，repo2} 等，其中：
    * ： 匹配不包含 '/' 的任何字段。
    **：匹配包含 '/' 的任何字段。
    ? ：匹配任何单个非 '/' 的字符。
    {选项1,选项2,...}：同时匹配多个选项。
  retentions.[N].rules.[N].scope_selectors.{*}.[N].extras
    string    预留字段
  retentions.[N].rules.[N].repo_scope_mode
    string    repo选择模式，前端使用，可选regular、selection
  retentions.[N].trigger.type
    string    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  retentions.[N].trigger.trigger_settings.cron
    string    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
  retentions.[N].enabled
    boolean    是否开启策略
  retentions.[N].name
    string    策略名称
  retentions.[N].namespace_id
    integer    命名空间ID
  retentions.[N].namespace_name
    string    命名空间名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "retentions": [
    {
      "algorithm": "or",
      "enabled": true,
      "id": 34,
      "name": "abc",
      "namespace_id": 51,
      "namespace_name": "abc",
      "rules": [
        {
          "action": "retain",
          "disabled": false,
          "id": 0,
          "params": {
            "latestPulledN": 111
          },
          "priority": 0,
          "repo_scope_mode": "regular",
          "scope_selectors": {
            "repository": [
              {
                "decoration": "repoMatches",
                "extras": "",
                "kind": "doublestar",
                "pattern": "abc"
              }
            ]
          },
          "tag_selectors": [
            {
              "decoration": "matches",
              "extras": "",
              "kind": "doublestar",
              "pattern": "abc"
            }
          ],
          "template": "latestPulledN"
        }
      ],
      "trigger": {
        "trigger_settings": {
          "cron": "0 19 14 * * ?"
        },
        "type": "scheduled"
      }
    }
  ],
  "total": 3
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
