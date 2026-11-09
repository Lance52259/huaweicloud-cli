# UpdateProtectedTag

更新仓库保护Tag

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/protected-tag`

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
  --tag_name
    required    string    query    **参数解释：**
    保护分Tag或通配符列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --[N]
    optional    array<object>    body    保护Tag权限列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateProtectedTag/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateProtectedTag/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "tag_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateProtectedTag/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    保护Tag ID。
    **取值范围：**
    1-2147483647
  name
    string    **参数解释：**
    分支名称或通配符。
    **取值范围：**
    不涉及
  actions.[N].action
    string    **参数解释：**
    事件名称。
    **取值范围：**
    不涉及。
  actions.[N].enable
    boolean    **参数解释：**
    是否启用。
    **取值范围：**
    - true，开启规则限制。
    - false，未开启规则限制。
  actions.[N].users.[N]
    array<object>    **参数解释：**
    白名单用户列表。
    **取值范围：**
    不涉及。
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
    角色ID。
    **取值范围：**
    1-2147483647
  actions.[N].roles.[N].name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    不涉及。
  actions.[N].roles.[N].related_role_id
    string    **参数解释：** 
    关联角色ID。
    **取值范围：**
    不涉及。
  actions.[N].roles.[N].chinese_name
    string    **参数解释：**
    角色中文名。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "action": "create",
      "enable": true,
      "roles": [
        {
          "chinese_name": "项目管理员",
          "id": 23836595,
          "name": "Administrator",
          "related_role_id": "7a96af96176e4f728f571b8af8551dec"
        }
      ],
      "user_teams": [
        {
          "id": 251,
          "name": "team-2"
        }
      ],
      "users": [
        {
          "avatar_url": "",
          "id": 9124,
          "name": "user1",
          "nick_name": "name",
          "state": "active",
          "tenant_name": "t1",
          "username": "c369c68f1ff84679b5a8ed904d8bff1c"
        }
      ]
    }
  ],
  "id": 124612,
  "name": "ttt6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
