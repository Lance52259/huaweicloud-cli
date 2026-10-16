# ShowNotificationSubscription

获取仓库通知设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/notification-subscriptions/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowNotificationSubscription/v4 --cli-profile=profileName --repository_id=1 --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
    "url": "https://example.com/webhook/send?key=xxxx"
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
