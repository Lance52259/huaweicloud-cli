# CreateProjectProtectedBranches

创建项目下保护分支

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/protected-branches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释：**
    保护分支名称。
    **取值范围**
    字符串长度不少于1，不超过1000。
  --actions.[N].action
    optional    string    body    **参数解释：**
    事件名称。
    **取值范围：push 提交,merge 合并**
    字符串长度不少于1，不超过1000。
  --actions.[N].addition_switchers.[N].enable
    optional    boolean    body    **参数解释：**
    强制操作是否开启。
  --actions.[N].addition_switchers.[N].name
    optional    string    body    **参数解释：**
    强制操作名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  --actions.[N].enable
    optional    boolean    body    **参数解释：**
    是否启用。
  --actions.[N].related_role_ids.[N]
    optional    array<string>    body    **参数解释：**
    关联角色ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --actions.[N].user_ids.[N]
    optional    array<integer>    body    **参数解释：**
    用户ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    Integer
    **默认取值：**
    不涉及。
  --actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **参数解释：**
    成员组ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actions": [
      {
        "action": "push",
        "addition_switchers": [
          {
            "enable": true,
            "name": "string"
          }
        ],
        "enable": true,
        "related_role_ids": [
          {}
        ],
        "user_ids": [
          {}
        ],
        "user_team_ids": [
          {}
        ]
      }
    ],
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo CreateProjectProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    保护分支唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    保护分支名称
    **取值范围：**
    字符串长度不少于1，不超过1000。
    **约束限制：**
    不涉及
    **默认取值：**
    不涉及
  actions.[N].action
    string    **参数解释：**
    事件名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  actions.[N].enable
    boolean    **参数解释：**
    是否启用。
  actions.[N].users.[N]
    array<object>    用户信息
  actions.[N].user_teams.[N].id
    integer    **参数解释：**
    用户组ID。
    **取值范围：**
    1-2147483647
  actions.[N].user_teams.[N].name
    string    **参数解释：**
    用户组名称。
    **取值范围：**
    不涉及。
  actions.[N].roles.[N].id
    integer    **参数解释：**
    角色唯一标识。
  actions.[N].roles.[N].name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  actions.[N].roles.[N].related_role_id
    string    **参数解释：**
    角色id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  actions.[N].roles.[N].chinese_name
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  actions.[N].addition_switchers.[N].name
    string    **参数解释：**
    强制操作名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  actions.[N].addition_switchers.[N].enable
    boolean    **参数解释：**
    强制操作是否开启。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "action": "push",
      "addition_switchers": [
        {
          "enable": false,
          "name": "allowed_force_push"
        }
      ],
      "enable": true,
      "roles": [
        {
          "chinese_name": "管理员",
          "id": 35471438,
          "name": "Administrator",
          "related_role_id": "e134545ad4724ea0b77a00a0fec5cd4c"
        }
      ],
      "user_teams": [
        {
          "id": 312,
          "name": "team1"
        }
      ],
      "users": [
        {
          "avatar_path": null,
          "avatar_url": null,
          "email": null,
          "error_message": null,
          "id": 9087,
          "name": "test11",
          "name_cn": null,
          "nick_name": "",
          "state": "blocked",
          "tenant_name": "devcloud_codehub_l00314597_01",
          "username": "04ef19ad5eaf4b8c9cf2451d3536202d",
          "web_url": null
        }
      ]
    },
    {
      "action": "merge",
      "addition_switchers": null,
      "enable": true,
      "roles": [],
      "user_teams": [],
      "users": []
    }
  ],
  "id": 260,
  "name": "212"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
