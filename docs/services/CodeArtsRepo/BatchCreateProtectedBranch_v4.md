# BatchCreateProtectedBranch

批量创建仓库保护分支

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/protected-branches`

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
  --names.[N]
    required    array<string>    body    **参数解释：**
    保护分支名或通配符数组。
    **约束限制：**
    必传，每项需要至少能匹配到一个分支。
    **取值范围：**
    字符串
    **默认取值：**
    不涉及
  --actions.[N]
    optional    array<object>    body    **参数解释：**
    事件设置列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actions": [
      {}
    ],
    "names": [
      {}
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo BatchCreateProtectedBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    保护分支ID。
    **取值范围：**
    1-2147483647
  [N].name
    string    **参数解释：**
    分支名称或通配符。
    **取值范围：**
    不涉及。
  [N].actions.[N].action
    string    **参数解释：**
    事件名称。
    **取值范围：**
    不涉及。
  [N].actions.[N].enable
    boolean    **参数解释：**
    是否启用。
    **取值范围：**
    - true，开启规则限制。
    - false，未开启规则限制。
  [N].actions.[N].users.[N]
    array<object>    **参数解释：**
    白名单用户列表。
    **取值范围：**
    不涉及。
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
    角色ID。
    **取值范围：**
    1-2147483647
  [N].actions.[N].roles.[N].name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    不涉及。
  [N].actions.[N].roles.[N].related_role_id
    string    **参数解释：** 
    关联角色ID。
    **取值范围：**
    不涉及。
  [N].actions.[N].roles.[N].chinese_name
    string    **参数解释：**
    角色中文名。
    **取值范围：**
    不涉及。
```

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
            "chinese_name": "Committer",
            "id": 23836589,
            "name": "Committer",
            "related_role_id": "8425999e92974f2980b76b08ad423aa1"
          },
          {
            "chinese_name": "开发人员",
            "id": 23836590,
            "name": "Developer",
            "related_role_id": "f2464b129b064a6a988734a73c3f366b"
          },
          {
            "chinese_name": "项目经理",
            "id": 23836594,
            "name": "Project manager",
            "related_role_id": "6115a3ddd9044e288c558d1ae827a732"
          },
          {
            "chinese_name": "测试经理",
            "id": 23836597,
            "name": "Test manager",
            "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenantName",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      },
      {
        "action": "merge",
        "enable": true,
        "roles": [
          {
            "chinese_name": "Committer",
            "id": 23836589,
            "name": "Committer",
            "related_role_id": "8425999e92974f2980b76b08ad423aa1"
          },
          {
            "chinese_name": "开发人员",
            "id": 23836590,
            "name": "Developer",
            "related_role_id": "f2464b129b064a6a988734a73c3f366b"
          },
          {
            "chinese_name": "项目管理员",
            "id": 23836595,
            "name": "Administrator",
            "related_role_id": "7a96af96176e4f728f571b8af8551dec"
          },
          {
            "chinese_name": "测试经理",
            "id": 23836597,
            "name": "Test manager",
            "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenantName",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      }
    ],
    "id": 2112012344,
    "name": "t*"
  },
  {
    "actions": [
      {
        "action": "push",
        "enable": true,
        "roles": [
          {
            "chinese_name": "Committer",
            "id": 23836589,
            "name": "Committer",
            "related_role_id": "8425999e92974f2980b76b08ad423aa1"
          },
          {
            "chinese_name": "开发人员",
            "id": 23836590,
            "name": "Developer",
            "related_role_id": "f2464b129b064a6a988734a73c3f366b"
          },
          {
            "chinese_name": "项目经理",
            "id": 23836594,
            "name": "Project manager",
            "related_role_id": "6115a3ddd9044e288c558d1ae827a732"
          },
          {
            "chinese_name": "测试经理",
            "id": 23836597,
            "name": "Test manager",
            "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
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
            "id": 9124,
            "name": "test_user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenant",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      },
      {
        "action": "merge",
        "enable": true,
        "roles": [
          {
            "chinese_name": "Committer",
            "id": 23836589,
            "name": "Committer",
            "related_role_id": "8425999e92974f2980b76b08ad423aa1"
          },
          {
            "chinese_name": "开发人员",
            "id": 23836590,
            "name": "Developer",
            "related_role_id": "f2464b129b064a6a988734a73c3f366b"
          },
          {
            "chinese_name": "项目管理员",
            "id": 23836595,
            "name": "Administrator",
            "related_role_id": "7a96af96176e4f728f571b8af8551dec"
          },
          {
            "chinese_name": "测试经理",
            "id": 23836597,
            "name": "Test manager",
            "related_role_id": "24f72d0b611746c3a43da596ea5065f5"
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
            "id": 9124,
            "name": "user",
            "nick_name": "user",
            "state": "active",
            "tenant_name": "tenant",
            "username": "c369c68f1ff84679b5a8ed904d8bff1c"
          }
        ]
      }
    ],
    "id": 2112012345,
    "name": "test"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
