# ListGroupWebhooks

获取代码组下Webhook列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/hooks`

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
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListGroupWebhooks/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
  },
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
    "id": 2,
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
    "token": "************",
    "token_type": "X-Repo-Token",
    "updated_at": "2024-10-15T22:30:24+08:00",
    "url": "https://demo1.com"
  }
]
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
