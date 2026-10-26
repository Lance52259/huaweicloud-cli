# CreateCommit

创建提交信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/commits`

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
  --actions.[N].action
    required    string    body    **参数解释：**
    要执行的操作。
    **取值范围：**
    - create，创建文件。
    - create_dir，创建目录。
    - update，更新。
    - move，移动。
    - delete，删除。
    - chmod，更改权限。
  --actions.[N].file_path
    required    string    body    **参数解释：**
    文件路径。
    **取值范围：**
    不涉及。
  --branch
    required    string    body    **参数解释：**
    分支名称。
    **取值范围：**
    不涉及。
  --commit_message
    required    string    body    **参数解释：**
    提交信息。
    **取值范围：**
    不涉及。
  --actions.[N].content
    optional    string    body    **参数解释：**
    文件内容。
    **取值范围：**
    不涉及。
  --actions.[N].encoding
    optional    string    body    **参数解释：**
    编码方式。
    **取值范围：**
    - text。
    - base64.
  --actions.[N].execute_filemode
    optional    boolean    body    **参数解释：**
    执行文件模式。
    **取值范围：**
    - true，启用文件上的执行标志。
    - false，禁用文件上的执行标志
  --actions.[N].last_commit_id
    optional    boolean    body    **参数解释：**
    上次已知的文件提交ID。
    **取值范围：**
    不涉及。
  --actions.[N].previous_path
    optional    string    body    **参数解释：**
    上一个路径。
    **取值范围：**
    不涉及。
  --author_email
    optional    string    body    **参数解释：**
    作者邮箱。
     **取值范围：**
    不涉及。
  --author_name
    optional    string    body    **参数解释：**
    作者名称。
     **取值范围：**
    不涉及。
  --force
    optional    boolean    body    **参数解释：**
    是否强制提交。
    **取值范围：**
    - true，强制提交。
    - false，非强制提交
  --start_branch
    optional    string    body    **参数解释：**
    从该分支开始新的提交。
     **取值范围：**
    不涉及。
  --stats
    optional    boolean    body    **参数解释：**
    是否包括提交统计信息。
    **取值范围：**
    - true，包括提交统计信息。
    - false，不包括提交统计信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateCommit/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateCommit/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actions": [
      {
        "action": "value",
        "content": "value",
        "encoding": "value",
        "execute_filemode": true,
        "file_path": "value",
        "last_commit_id": true,
        "previous_path": "value"
      }
    ],
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "force": true,
    "start_branch": "value",
    "stats": true
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo CreateCommit/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "author_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "author_email": "example@example.com",
  "author_name": "example",
  "authored_date": "2025-01-22T02:56:21Z",
  "code_changes": null,
  "committed_date": "2025-01-22T02:56:21Z",
  "committer_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "committer_email": "example@example.com",
  "committer_name": "example",
  "created_at": "2025-01-22T02:56:21Z",
  "gpg_nick_name": null,
  "gpg_primary_key_id": null,
  "gpg_tenant_name": null,
  "gpg_user_name": null,
  "id": "d9586a73454ecceb12a53800c293174d601bd4e1",
  "last_pipeline": null,
  "merge_request": null,
  "message": "1234test",
  "name": null,
  "nick_name": "test",
  "open_gpg_verified": null,
  "parent_ids": [
    "ce25367f2d97093130bc7822ef48d1bb5bd18d86"
  ],
  "project_id": 2112029050,
  "relate_url": null,
  "short_id": "131ef0cb",
  "stats": {
    "additions": 0,
    "deletions": 0,
    "total": 0
  },
  "status": null,
  "tenant_name": "test",
  "title": "1234test",
  "user_name": "test",
  "verification_status": 0
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
