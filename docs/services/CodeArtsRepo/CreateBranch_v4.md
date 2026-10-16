# CreateBranch

创建分支

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/branches`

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
  --branch
    required    string    body    **参数解释：**
    分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
  --ref
    required    string    body    **参数解释：**
    基于分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    分支描述。
     **约束限制：**
    无。
     **取值范围：**
    字符串长度不少于1，不超过2000。
    **默认取值：**
    不涉及。
  --related_ids.[N]
    optional    array<string>    body    **参数解释：**
    关联工作项列表。
     **约束限制：**
    无。
     **取值范围：**
    无。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateBranch/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateBranch/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "branch": "value",
    "description": "value",
    "ref": "value",
    "related_ids": [
      {}
    ]
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "can_delete": null,
  "can_download": null,
  "can_push": null,
  "can_read": null,
  "commit": {
    "author_avatar_url": null,
    "author_email": "****",
    "author_name": "****",
    "authored_date": "2025-06-27T01:52:33Z",
    "committed_date": "2025-06-27T01:52:33Z",
    "committer_avatar_url": null,
    "committer_email": "****",
    "committer_name": "****",
    "created_at": "2025-06-27T01:52:33Z",
    "gpg_nick_name": null,
    "gpg_primary_key_id": null,
    "gpg_tenant_name": null,
    "gpg_user_name": null,
    "id": "****",
    "message": "****",
    "name": null,
    "nick_name": null,
    "open_gpg_verified": null,
    "parent_ids": [
      "6ac4a7f56d28c9b76d3a7210608f496c519058be"
    ],
    "relate_url": null,
    "short_id": "****",
    "tenant_name": null,
    "title": "更新 ere",
    "user_name": null,
    "verification_status": null
  },
  "create_source": "master",
  "create_source_exists": true,
  "created_at": "2025-07-18T11:24:46+08:00",
  "creator": {
    "avatar_path": null,
    "avatar_url": "",
    "email": "****",
    "error_message": null,
    "id": "****",
    "name": "****",
    "name_cn": "****",
    "nick_name": "****",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "****",
    "username": "****",
    "web_url": "https://example.com/****"
  },
  "default": false,
  "description": "****",
  "diverging_commit_counts": {
    "ahead": 0,
    "behind": 0
  },
  "latest_pipeline": null,
  "merged": false,
  "name": "b6",
  "opened_mr_count": 0,
  "protected": false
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
