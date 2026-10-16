# CreateCommitRevert

回退提交

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/commits/{{sha}}/revert`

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

1. 执行 `hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "branch": "value",
    "message": "value",
    "with_new_merge_request": true
  },
  "path": {
    "repository_id": 1,
    "sha": "value"
  }
}
```

```bash
hcloud CodeArtsRepo CreateCommitRevert/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
