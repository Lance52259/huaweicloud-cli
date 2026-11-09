# CreateCommitRevert

回退提交

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/commits/{{sha}}/revert`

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
  --sha
    required    string    path    **参数解释：**
    回退的CommitId
    **取值范围：**
    字符串长度40。
  --branch
    required    string    body    revert目标分支
  --message
    optional    string    body    提交信息
  --with_new_merge_request
    optional    boolean    body    是否使用创建MR的形式Revert
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch": "string",
    "message": "string",
    "with_new_merge_request": true
  },
  "path": {
    "repository_id": 1,
    "sha": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  message
    string    消息
  parent_ids.[N]
    array<string>    父节点提交ID
  authored_date
    string    创建该分支的时间
  author_name
    string    创建者名称
  author_email
    string    创建者邮箱
  committed_date
    string    代码提交的日期和时间
  committer_name
    string    提交者名称
  committer_email
    string    提交者邮箱
  open_gpg_verified
    boolean    是否打开gpg校验
  verification_status
    integer    验证状态
  gpg_primary_key_id
    string    GPG公钥的标识符
  name
    string    用户名
  gpg_nick_name
    string    昵称
  gpg_tenant_name
    string    租户名
  gpg_user_name
    string    特定GPG用户相关的信息
  short_id
    string    8位commitId
  created_at
    string    创建时间
  title
    string    标题
  author_avatar_url
    string    作者头像url
  committer_avatar_url
    string    提交人头像url
  state
    string    以创建MR的形式Revert结果
  cherry_pick_branch_name
    string    CherryPick临时分支名
  revert_branch_name
    string    Revert临时分支名
  iid
    integer    变更请求 iid,仅变更请求返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "author_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "author_email": "example@example.com",
  "author_name": "example",
  "authored_date": "2025-01-22T02:56:21Z",
  "cherry_pick_branch_name": null,
  "committed_date": "2025-01-22T02:56:21Z",
  "committer_avatar_url": "https://example.com/w3lab/rest/yellowpage/face/30042607/120",
  "committer_email": "example",
  "committer_name": "example",
  "created_at": "2025-01-22T02:56:21Z",
  "gpg_nick_name": null,
  "gpg_primary_key_id": null,
  "gpg_tenant_name": null,
  "gpg_user_name": null,
  "id": "131ef0cb7f641df3590980fa0fb54acb19a573c2",
  "iid": null,
  "message": "revert",
  "name": null,
  "open_gpg_verified": null,
  "parent_ids": [
    "ce25367f2d97093130bc7822ef48d1bb5bd18d86"
  ],
  "revert_branch_name": "revert-commit-0c1239xsd43243-auto",
  "short_id": "131ef0cb",
  "state": "success",
  "title": "新建文件 Source/rusoft/BRD_RU/radiosw/cmake/utiles.cmake",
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
