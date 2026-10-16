# ShowProtectedTag

获取仓库保护Tag

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/protected-tag`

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
  --tag_name
    required    string    query    **参数解释：**
    保护分Tag或通配符列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowProtectedTag/v4 --cli-profile=profileName --repository_id=1 --tag_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
