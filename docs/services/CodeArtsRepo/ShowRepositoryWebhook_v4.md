# ShowRepositoryWebhook

获取仓库下单个Webhook数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/hooks/{{hook_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --hook_id
    required    integer    path    **参数解释：**
     Webhook id。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryWebhook/v4 --cli-profile=profileName --hook_id=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    **参数解释：**
    webhook地址。
    **取值范围：**
    字符串长度不少于0，不超过500。
  push_events
    boolean    **参数解释：**
    是否启用推送事件。
  push_events_branch_regex_filter
    string    **参数解释：**
    推送事件分支过滤正则规则。
    **取值范围：**
    字符串长度不少于0，不超过500。
  note_plain_text_filter.[N]
    array<string>    **参数解释：**
    评论事件文本过滤规则。
    **取值范围：**
    字符串长度不少于0，不超过50，不能超过10个。
  tag_push_events
    boolean    **参数解释：**
    是否启用Tag推送事件。
  merge_requests_events
    boolean    **参数解释：**
    是否启用合并请求事件。
  note_events
    boolean    **参数解释：**
    是否启用评论事件。
  token
    string    **参数解释：**
    token值，作为返回值时会使用掩码代替实际值。
    **取值范围：**
    字符串长度不少于0，不超过2000。
  token_type
    string    **参数解释：**
    token类型，默认为X-Repo-Token。
    **取值范围：**
    字符串长度不少于0，不超过200。
  name
    string    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于0，不超过200。
  description
    string    **参数解释：**
    描述。
    **取值范围：**
    字符串长度不少于0，不超过200。
  event_cfgs.[N].event_type
    string    **参数解释：**
    事件类型。
    **取值范围：**
    最小1个字节，最大255字节
  event_cfgs.[N].cfgs
    string    **参数解释：**
    配置信息。
    **取值范围：**
    最小1个字节，最大255字节
  project_cfgs.[N].branch_type
    integer    **参数解释：**
    分支类型。
    **取值范围：**
    - 0，文本。
    - 1，通配符。
    - 2，正则。
  project_cfgs.[N].branch
    string    **参数解释：**
    分支名配置。
    **取值范围：**
    最小1个字节，最大255字节
  project_cfgs.[N].project_type
    integer    **参数解释：**
    仓库名类型。
    **取值范围：**
    - 0，文本。
    - 1，通配符。
    - 2，正则。
  project_cfgs.[N].project
    string    **参数解释：**
    仓库名配置。
    **取值范围：**
    最小1个字节，最大255字节
  branch_cfgs.[N].branch_type
    integer    **参数解释：**
    分支类型。
    **取值范围：**
    - 0，文本。
    - 1，通配符。
    - 2，正则。
  branch_cfgs.[N].branch
    string    **参数解释：**
    分支名配置。
    **取值范围：**
    最小1个字节，最大255字节
  branch_cfgs.[N].project_type
    integer    **参数解释：**
    仓库名类型。
    **取值范围：**
    - 0，文本。
    - 1，通配符。
    - 2，正则。
  branch_cfgs.[N].project
    string    **参数解释：**
    仓库名配置。
    **取值范围：**
    最小1个字节，最大255字节
  id
    integer    **参数解释：**
    Webhook id。
  created_at
    string    **参数解释：**
    创建时间。
    **参数解释：**
    yyyy-MM-dd'T'HH:mm:ss.SSSXXX
  updated_at
    string    **参数解释：**
    更新时间。
    **参数解释：**
    yyyy-MM-dd'T'HH:mm:ss.SSSXXX
  service
    string    **参数解释：**
    内部服务名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2024-10-15T22:30:24+08:00",
  "description": "代码检查",
  "id": 1,
  "merge_requests_events": false,
  "name": "代码检查",
  "note_events": false,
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
