# UpdateGroupWebhook

更新代码组下单个Webhook数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/groups/{{group_id}}/hooks/{{hook_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
  --hook_id
    required    integer    path    **参数解释：**
     Webhook id。
  --name
    required    string    body    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于0，不超过200。
  --url
    required    string    body    **参数解释：**
    webhook地址。
    **取值范围：**
    字符串长度不少于0，不超过500。
  --description
    optional    string    body    **参数解释：**
    描述。
    **取值范围：**
    字符串长度不少于0，不超过200。
  --merge_requests_events
    optional    boolean    body    **参数解释：**
    是否启用合并请求事件。
    **约束限制：**
    push_events，tag_push_events，merge_requests_events，note_events至少传一个为true
  --note_events
    optional    boolean    body    **参数解释：**
    是否启用评论事件。
    **约束限制：**
    push_events，tag_push_events，merge_requests_events，note_events至少传一个为true
  --note_plain_text_filter.[N]
    optional    array<string>    body    **参数解释：**
    评论事件文本过滤规则。
    **取值范围：**
    字符串长度不少于0，不超过50，不能超过10个。 
    **约束限制：**
    note_plain_text_filter与note_events联动，当note_events为true时note_plain_text_filter需传值正则
  --push_events
    optional    boolean    body    **参数解释：**
    是否启用推送事件。
    **约束限制：**
    push_events，tag_push_events，merge_requests_events，note_events至少传一个为true
  --push_events_branch_regex_filter
    optional    string    body    **参数解释：**
    推送事件分支过滤正则规则。
    **取值范围：**
    字符串长度不少于0，不超过500。   
    **约束限制：**
    push_events_branch_regex_filter与push_events联动，当push_events为true时push_events_branch_regex_filter需传值正则
  --tag_push_events
    optional    boolean    body    **参数解释：**
    是否启用Tag推送事件。
    **约束限制：**
    push_events，tag_push_events，merge_requests_events，note_events至少传一个为true
  --token
    optional    string    body    **参数解释：**
    token值，作为返回值时会使用掩码代替实际值。
    **取值范围：**
    字符串长度不少于0，不超过2000。
  --token_type
    optional    string    body    **参数解释：**
    token类型，默认为X-Repo-Token。
    **取值范围：**
    字符串长度不少于0，不超过200。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateGroupWebhook/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateGroupWebhook/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "merge_requests_events": true,
    "name": "value",
    "note_events": true,
    "note_plain_text_filter": [
      {}
    ],
    "push_events": true,
    "push_events_branch_regex_filter": "value",
    "tag_push_events": true,
    "token": "value",
    "token_type": "value",
    "url": "value"
  },
  "path": {
    "group_id": 1,
    "hook_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateGroupWebhook/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2024-10-15T22:30:24+08:00",
  "description": "代码检查",
  "event_cfgs": [
    {
      "cfgs": {
        "compare_type": null,
        "pattern": ""
      },
      "event_type": "cr-comment-added"
    }
  ],
  "id": 1,
  "merge_requests_events": false,
  "name": "代码检查",
  "note_events": false,
  "project_cfgs": [
    {
      "branch": "",
      "branch_type": null,
      "project": "",
      "project_type": 0
    }
  ],
  "push_events": true,
  "push_events_branch_regex_filter": ".*",
  "tag_push_events": true,
  "token": "",
  "token_type": "X-Repo-Token",
  "updated_at": "2024-10-15T22:30:24+08:00",
  "url": "https://demo.com"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
