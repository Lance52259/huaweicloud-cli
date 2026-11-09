# ListProjectProtectedBranches

获取项目下保护分支列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/protected-branches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    保护分支名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --user_actions
    optional    boolean    query    **参数解释：**
    是否使用actions权限点的返回内容。
    **取值范围：**
    字符串长度不少于1，不超过2000。
  --view
    optional    string    query    **参数解释：**
    参数值只有simple ，意为使用简单模式，只返回名称。
    **取值范围：**
    字符串长度不少于1，不超过2000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value",
    "user_actions": true,
    "view": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListProjectProtectedBranches/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    保护分支唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  [N].name
    string    **参数解释：**
    保护分支名称
    **取值范围：**
    字符串长度不少于1，不超过1000。
    **约束限制：**
    不涉及
    **默认取值：**
    不涉及
  [N].actions.[N].action
    string    **参数解释：**
    事件名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].actions.[N].enable
    boolean    **参数解释：**
    是否启用。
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
        "action": "push",
        "addition_switchers": [
          {
            "enable": false,
            "name": "allowed_force_push"
          }
        ],
        "enable": true,
        "roles": [],
        "user_teams": [],
        "users": []
      },
      {
        "action": "merge",
        "addition_switchers": null,
        "enable": false,
        "roles": null,
        "user_teams": null,
        "users": null
      }
    ],
    "id": 250,
    "name": 3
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
