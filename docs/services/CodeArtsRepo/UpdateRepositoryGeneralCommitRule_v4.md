# UpdateRepositoryGeneralCommitRule

修改仓库通用提交规则

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/general-commit-rule`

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
  --deny_delete_tag
    optional    boolean    body    **参数解释：**
    是否不允许删除Tags。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，不允许删除Tags。
    - false，允许删除Tags。
    **默认取值：**
    不涉及。
  --deny_force_push
    optional    boolean    body    **参数解释：**
    是否禁止强制推送。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止强制推送。
    - false，允许强制推送。
    **默认取值：**
    不涉及。
  --prevent_secrets
    optional    boolean    body    **参数解释：**
    是否阻止包含涉密文件的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，阻止包含涉密文件的提交。
    - false，允许包含涉密文件的提交。
    **默认取值：**
    不涉及。
  --reject_not_signed_by_gpg
    optional    boolean    body    **参数解释：**
    是否拒绝未GPG签名的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，拒绝未GPG签名的提交。
    - false，允许未GPG签名的提交。
    **默认取值：**
    不涉及。
  --reject_unsigned_commits
    optional    boolean    body    **参数解释：**
    是否拒绝未Signed-off-by签名的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，拒绝未Signed-off-by签名的提交。
    - false，允许未Signed-off-by签名的提交。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "deny_delete_tag": true,
    "deny_force_push": true,
    "prevent_secrets": true,
    "reject_not_signed_by_gpg": true,
    "reject_unsigned_commits": true
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateRepositoryGeneralCommitRule/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  reject_unsigned_commits
    boolean    **参数解释：**
    是否拒绝未Signed-off-by签名的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，拒绝未Signed-off-by签名的提交。
    - false，允许未Signed-off-by签名的提交。
    **默认取值：**
    不涉及。
  reject_not_signed_by_gpg
    boolean    **参数解释：**
    是否拒绝未GPG签名的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，拒绝未GPG签名的提交。
    - false，允许未GPG签名的提交。
    **默认取值：**
    不涉及。
  deny_delete_tag
    boolean    **参数解释：**
    是否不允许删除Tags。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，不允许删除Tags。
    - false，允许删除Tags。
    **默认取值：**
    不涉及。
  prevent_secrets
    boolean    **参数解释：**
    是否阻止包含涉密文件的提交。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，阻止包含涉密文件的提交。
    - false，允许包含涉密文件的提交。
    **默认取值：**
    不涉及。
  deny_force_push
    boolean    **参数解释：**
    是否禁止强制推送。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，禁止强制推送。
    - false，允许强制推送。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deny_delete_tag": true,
  "deny_force_push": true,
  "prevent_secrets": true,
  "reject_not_signed_by_gpg": true,
  "reject_unsigned_commits": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
