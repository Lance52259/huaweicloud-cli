# UpdateRepositoryGeneralPolicy

修改仓库通用策略

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/general-policy`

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
  --branch_name_regex
    optional    string    body    **参数解释：**
    分支名规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --create_branch_whitelist_user_ids
    optional    string    body    **参数解释：**
    开发人员创建分支权限例外白名单。多个用户ID使用逗号分隔。
  --disable_fork
    optional    boolean    body    **参数解释：**
    是否禁止fork该仓库。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止fork。
    - false，允许fork。
    **默认取值：**
    不涉及。
  --forbidden_developer_create_branch
    optional    boolean    body    **参数解释：**
    是否禁止开发者创建分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止开发者创建分支。
    - false，允许开发者创建分支。
  --generate_pre_merge_ref
    optional    boolean    body    **参数解释：**
    是否预合并MR。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止预合并MR。
    - false，允许预合并MR。
    **默认取值：**
    不涉及。
  --repo_encryption_enabled
    optional    boolean    body    **参数解释：**
    是否开启仓库加密。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，开启仓库加密。
    - false，关闭仓库加密。
  --tag_name_regex
    optional    string    body    **参数解释：**
    Tag名规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "branch_name_regex": "value",
    "create_branch_whitelist_user_ids": "value",
    "disable_fork": true,
    "forbidden_developer_create_branch": true,
    "generate_pre_merge_ref": true,
    "repo_encryption_enabled": true,
    "tag_name_regex": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_name_regex": "^[0-9]*$",
  "create_branch_whitelist_users": [
    {
      "id": "198,",
      "nick_name": "test_01",
      "tenant_name": "test",
      "user_id": "9458,",
      "user_name": "test_01"
    },
    {
      "id": "198,",
      "nick_name": "test_02",
      "tenant_name": "t",
      "user_id": "1234,",
      "user_name": "test_02"
    }
  ],
  "disable_fork": true,
  "forbidden_developer_create_branch": true,
  "generate_pre_merge_ref": true,
  "tag_name_regex": "^[0-9]*$"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
