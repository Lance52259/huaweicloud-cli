# UpdateRepositoryGeneralPolicy

修改仓库通用策略

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/general-policy`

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch_name_regex": "string",
    "create_branch_whitelist_user_ids": "string",
    "disable_fork": true,
    "forbidden_developer_create_branch": true,
    "generate_pre_merge_ref": true,
    "repo_encryption_enabled": true,
    "tag_name_regex": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disable_fork
    boolean    **参数解释：**
    是否禁止fork该仓库。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止fork。
    - false，允许fork。
    **默认取值：**
    不涉及。
  generate_pre_merge_ref
    boolean    **参数解释：**
    是否预合并MR。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止预合并MR。
    - false，允许预合并MR。
    **默认取值：**
    不涉及。
  branch_name_regex
    string    **参数解释：**
    分支名规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  tag_name_regex
    string    **参数解释：**
    Tag名规则。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  forbidden_developer_create_branch
    boolean    **参数解释：**
    是否禁止开发者创建分支。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止开发者创建分支。
    - false，允许开发者创建分支。
  create_branch_whitelist_users.[N].id
    string    **参数解释：**
    主键ID。
  create_branch_whitelist_users.[N].user_id
    string    **参数解释：**
    用户ID。
  create_branch_whitelist_users.[N].user_name
    string    **参数解释：**
    用户名。
  create_branch_whitelist_users.[N].nick_name
    string    **参数解释：**
    昵称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  create_branch_whitelist_users.[N].tenant_name
    string    **参数解释：**
    租户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  repo_encryption_enabled
    boolean    **参数解释：**
    是否开启仓库加密。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，开启仓库加密。
    - false，关闭仓库加密。
  repo_encryption_status.id
    integer    **参数解释：**
    仓库加密状态ID。
    **取值范围：**
    不涉及。
  repo_encryption_status.status
    string    **参数解释：**
    仓库加密状态
    **取值范围：**
    - encrypting，加密中。
    - encrypted，已加密。
    - decrypting，解密中。
    - decrypted，已解密。
    **默认取值：**
    不涉及。
  repo_encryption_status.last_encryption_at
    string    **参数解释：**
    最近加密时间。
    **取值范围：**
    不涉及。
  repo_encryption_status.last_decryption_at
    string    **参数解释：**
    最近解密时间。
    **取值范围：**
    不涉及。
  repo_encryption_status.is_consistent
    boolean    **参数解释：**
    是否开启仓库加密。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，开启仓库加密。
    - false，关闭仓库加密。
```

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
