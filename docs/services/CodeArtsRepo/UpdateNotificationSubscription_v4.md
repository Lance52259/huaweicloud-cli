# UpdateNotificationSubscription

修改仓库通知设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/notification-subscriptions/subscription`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    required    string    query    **参数解释：**
    通知类型。
    **取值范围：**
      - internal_message，站内信。
      - email，邮件。
      - qyweixin，企业微信。
      - feishu，飞书。
      - dingding，钉钉。
  --config_source
    optional    string    body    **参数解释：**
    配置源。
  --enabled
    optional    boolean    body    **参数解释：**
    开启通知。
  --subscript_events.[N].action
    optional    string    body    **参数解释：**
    事件名。
    - create，创建。
    - open，开启。
    - update，更新。 
    - delete，删除。
    - merge，合并。
    - review，检视。 
    - approve，审核。
    - create_note，新建评审意见。
    - resolve_note，解决评审意见。
    - mention，被提及。
  --subscript_events.[N].enabled
    optional    boolean    body    **参数解释：**
    启用事件通知
  --subscript_events.[N].resource_type
    optional    string    body    **参数解释：**
    资源类型。
    - repo，仓库。
    - mr，合并请求。 
    - member，成员。
    - note，检视意见。
  --subscript_events.[N].role_ids.[N]
    optional    array<string>    body    **参数解释：**
    通知的角色ID列表
  --subscript_events.[N].role_names.[N]
    optional    array<string>    body    **参数解释：**
    通知的角色名称列表。
    - creator，创建者。
    - assignee，合并人。
    - reviewer，评审人。
    - scorer，审核人。
    - approver，检视人。
  --waring_repo_usage_rate
    optional    integer    body    **参数解释：**
    仓库使用量告警阈值（百分比）。
  --webhook_config.mention_phone
    optional    string    body    **参数解释：**
    手机号列表(需要base64编码)，提醒手机号对应的群成员（@某个成员），最长1000，每个最长30，“;”分隔符。
  --webhook_config.mention_users
    optional    string    body    **参数解释：**
    userid列表，提醒群中的指定成员（@某个成员），最长1000，每个最长100，“;”分隔符。
  --webhook_config.token
    optional    string    body    **参数解释：**
    密钥。
  --webhook_config.url
    optional    string    body    **参数解释：**
    webhook的url (需要base64编码)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config_source": "repo",
    "enabled": true,
    "subscript_events": [
      {
        "action": "create",
        "enabled": true,
        "resource_type": "repo",
        "role_ids": [
          {}
        ],
        "role_names": [
          {}
        ]
      }
    ],
    "waring_repo_usage_rate": 60,
    "webhook_config": {
      "mention_phone": "string",
      "mention_users": "string",
      "token": "string",
      "url": "string"
    }
  },
  "path": {
    "repository_id": 1
  },
  "query": {
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateNotificationSubscription/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  repository_id
    integer    **参数解释：**
    仓库ID。
  enabled
    boolean    **参数解释：**
    开启通知。
  config_source
    string    **参数解释：**
    配置源。
  webhook_config.url
    string    **参数解释：**
    webhook的url。
  webhook_config.mention_users
    string    **参数解释：**
    userid列表，提醒群中的指定成员（@某个成员），最长1000，每个最长100，“;”分隔符。
  webhook_config.mention_phone
    string    **参数解释：**
    手机号列表，提醒手机号对应的群成员（@某个成员），最长1000，每个最长30，“;”分隔符。
  webhook_config.has_token
    boolean    **参数解释：**
    是否设置了token。
  waring_repo_usage_rate
    integer    **参数解释：**
    仓库使用量告警阈值（百分比）。
  subscript_events.[N].resource_type
    string    **参数解释：**
    资源类型。
    - repo，仓库。
    - mr，合并请求。 
    - member，成员。
    - note，检视意见。
  subscript_events.[N].action
    string    **参数解释：**
    事件名。
    - create，创建。
    - open，开启。
    - update，更新。 
    - delete，删除。
    - merge，合并。
    - review，检视。 
    - approve，审核。
    - create_note，新建评审意见。
    - resolve_note，解决评审意见。
    - mention，被提及。
  subscript_events.[N].enabled
    boolean    **参数解释：**
    启用事件通知
  subscript_events.[N].role_ids.[N]
    array<string>    **参数解释：**
    通知的角色ID列表
  subscript_events.[N].role_names.[N]
    array<string>    **参数解释：**
    通知的角色名称列表。
    - creator，创建者。
    - assignee，合并人。
    - reviewer，评审人。
    - scorer，审核人。
    - approver，检视人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_source": "repo",
  "enabled": true,
  "repository_id": 2111978605,
  "subscript_events": [
    {
      "action": "open",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "update",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "merge",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "review",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "approve",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "create_note",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "resolve_note",
      "enabled": true,
      "resource_type": "mr",
      "role_ids": null,
      "role_names": []
    },
    {
      "action": "delete",
      "enabled": true,
      "resource_type": "repo",
      "role_ids": [
        ""
      ],
      "role_names": null
    },
    {
      "action": "capacity_warning",
      "enabled": true,
      "resource_type": "repo",
      "role_ids": [
        ""
      ],
      "role_names": null
    }
  ],
  "waring_repo_usage_rate": 60,
  "webhook_config": {
    "mention_phone": "17812341234;18512341234;16712345678",
    "mention_users": "1;2",
    "url": "https://example.com/cgi-bin/webhook/send?key=xxxx"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.00401008",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
