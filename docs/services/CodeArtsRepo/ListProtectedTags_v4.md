# ListProtectedTags

获取仓库保护Tag列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/protected-tags`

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
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --search
    optional    string    query    **参数解释：**
    查询关键字，可模糊匹配保护Tag名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListProtectedTags/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProtectedTags/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListProtectedTags/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
        "action": "create",
        "enable": true,
        "roles": [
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
          },
          {
            "chinese_name": "customer_role_1",
            "id": 23836612,
            "name": "customer_role_1",
            "related_role_id": "31bcd56943f0491fbc2f410d163f70cc"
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
            "id": 9087,
            "name": "test11",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "04ef19ad5eaf4b8c9cf2451d3536202d"
          },
          {
            "avatar_url": "",
            "id": 9090,
            "name": "test3",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "ba1bd837aa09470ba4ccf0cebb837f89"
          },
          {
            "avatar_url": "",
            "id": 9093,
            "name": "test444",
            "nick_name": "",
            "state": "blocked",
            "tenant_name": "t1",
            "username": "a225d72a70df46c3a15915285be1eeb3"
          }
        ]
      }
    ],
    "id": 124607,
    "name": "ttt7"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
