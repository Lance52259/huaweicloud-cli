# BatchUpdateRepositoryFilePushPermissions

批量更新仓库文件推送权限

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/file-push-permissions`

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
  --permissions.[N].actions.[N].action
    optional    string    body    **参数解释：**
    事件名称。
    **约束限制：**
    不涉及。
    **取值范围：**
      - push，推送。
    **默认取值：**
    不涉及。
  --permissions.[N].actions.[N].enable
    optional    boolean    body    **参数解释：**
    是否启用。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，开启规则限制
    - false，关闭规则限制
    **默认取值：**
    不涉及。
  --permissions.[N].actions.[N].related_role_ids.[N]
    optional    array<string>    body    **参数解释：**
    关联角色ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --permissions.[N].actions.[N].user_ids.[N]
    optional    array<integer>    body    **参数解释：**
    用户ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    Integer
    **默认取值：**
    不涉及。
  --permissions.[N].actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **参数解释：**
    成员组ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --permissions.[N].id
    optional    integer    body    **参数解释：**
    仓库文件推送权限ID
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --permissions.[N].path
    optional    string    body    **参数解释：**
    目录路径或通配符
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "permissions": [
      {
        "actions": [
          {
            "action": "value",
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
        "id": 1,
        "path": "value"
      }
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo BatchUpdateRepositoryFilePushPermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "actions": [
      {
        "action": "push",
        "enable": true,
        "roles": [
          {
            "chinese_name": "项目经理",
            "id": 23836594,
            "name": "Project manager",
            "related_role_id": "6115a3ddd9044e288c558d1ae827a732"
          }
        ],
        "user_teams": [
          {
            "id": 247,
            "name": "team-1"
          }
        ],
        "users": [
          {
            "avatar_url": "",
            "id": 7574,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenant",
            "username": "a618e34bd5704be3ae3395dfede06041"
          }
        ]
      }
    ],
    "id": 44,
    "path": "33"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
