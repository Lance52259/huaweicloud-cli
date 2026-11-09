# ShowRepositoryGeneralPolicy

查看仓库通用策略

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/general-policy`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryGeneralPolicy/v4 --cli-profile=profileName --repository_id=1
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
