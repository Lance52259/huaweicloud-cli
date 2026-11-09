# ListProjectProtectedTags

获取指定项目的保护tag详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/protected-tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProjectProtectedTags/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    保护分支唯一标识。
  [N].source
    string    **参数解释：**
    来源。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].name
    string    **参数解释：**
    保护分支名称
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].action
    string    **参数解释：**
    动作。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].enable
    boolean    **参数解释：**
    是否开启。
  [N].actions.[N].levels
    string    **参数解释：**
    权限点。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].level_names
    string    **参数解释：**
    权限名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].users.[N]
    array<object>    用户信息
  [N].actions.[N].user_teams.[N].id
    integer    **参数解释：**
    用户组ID。
    **取值范围：**
    1-2147483647
  [N].actions.[N].user_teams.[N].name
    string    **参数解释：**
    用户组名称。
    **取值范围：**
    不涉及。
  [N].actions.[N].roles.[N].id
    integer    **参数解释：**
    角色唯一标识。
  [N].actions.[N].roles.[N].name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].roles.[N].related_role_id
    string    **参数解释：**
    角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].roles.[N].chinese_name
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].addition_switchers.[N].name
    string    **参数解释：**
    强制操作名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].addition_switchers.[N].enable
    boolean    **参数解释：**
    强制操作是否开启。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "actions": [
      {
        "action": "create",
        "enable": false,
        "roles": [
          {
            "chinese_name": "开发人员",
            "id": 1111,
            "name": "Developer",
            "related_role_id": "dfcd80a52b5e46cab86a8e1fa7ecd25a"
          }
        ],
        "user_teams": [
          {
            "id": 1111,
            "name": "team1"
          }
        ],
        "users": [
          {
            "avatar_path": null,
            "avatar_url": null,
            "email": null,
            "error_message": null,
            "id": 1111,
            "name": "user1",
            "name_cn": null,
            "nick_name": "",
            "state": "active",
            "tenant_name": "devcloud_test",
            "username": "user1",
            "web_url": null
          }
        ]
      }
    ],
    "id": 85,
    "name": "123",
    "project_id": "bf8e0877a109417ba0f184208b44fedc",
    "source": null,
    "updated_at": "2025-09-23T00:00:00Z"
  },
  {
    "actions": [
      {
        "action": "create",
        "enable": false,
        "roles": [
          {
            "chinese_name": "开发人员",
            "id": 1111,
            "name": "Developer",
            "related_role_id": "dfcd80a52b5e46cab86a8e1fa7ecd25a"
          }
        ],
        "user_teams": [
          {
            "id": 1111,
            "name": "team1"
          }
        ],
        "users": [
          {
            "avatar_path": null,
            "avatar_url": null,
            "custom_attributes": null,
            "email": null,
            "error_message": null,
            "id": 1111,
            "name": "user1",
            "name_cn": null,
            "nick_name": "",
            "state": "active",
            "tenant_name": "devcloud_test",
            "username": "user1",
            "web_url": null
          }
        ]
      }
    ],
    "id": 85,
    "name": "123",
    "project_id": "bf8e0877a109417ba0f184208b44fedc",
    "source": null,
    "updated_at": "2025-09-23T00:00:00Z"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Project Not Found。Project Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
