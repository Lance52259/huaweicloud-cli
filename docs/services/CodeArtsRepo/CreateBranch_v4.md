# CreateBranch

创建分支

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/repository/branches`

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
    optional    array<string>    body    关联工作项编号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateBranch/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateBranch/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch": "string",
    "description": "string",
    "ref": "string",
    "related_ids": [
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
hcloud CodeArtsRepo CreateBranch/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  name
    string    分支名称
  default
    boolean    是否为默认分支
  can_delete
    boolean    用户是否为默认分支
  can_read
    boolean    是否为默认分支
  can_download
    boolean    是否为默认分支
  can_push
    boolean    是否为默认分支
  commit.id
    string    id
  commit.message
    string    消息
  commit.parent_ids.[N]
    array<string>    父节点提交ID
  commit.authored_date
    string    创建该分支的时间
  commit.author_name
    string    创建者名称
  commit.author_email
    string    创建者邮箱
  commit.committed_date
    string    代码提交的日期和时间
  commit.committer_name
    string    提交者名称
  commit.committer_email
    string    提交者邮箱
  commit.open_gpg_verified
    boolean    是否打开gpg校验
  commit.verification_status
    integer    验证状态
  commit.gpg_primary_key_id
    string    GPG公钥的标识符
  commit.name
    string    用户名
  commit.gpg_nick_name
    string    昵称
  commit.gpg_tenant_name
    string    租户名
  commit.gpg_user_name
    string    特定GPG用户相关的信息
  commit.short_id
    string    短id
  commit.created_at
    string    创建时间
  commit.title
    string    标题
  commit.author_avatar_url
    string    author_avatar_url
  commit.committer_avatar_url
    string    committer_avatar_url
  commit.relate_url.[N].related_id
    string    关联工作项ID
  commit.relate_url.[N].related_url
    string    关联工作URL
  commit.nick_name
    string    标题
  commit.tenant_name
    string    tenant_name
  commit.user_name
    string    用户名
  commit.author_id
    integer    作者id
  merged
    boolean    所有提交是否合入到默认分支
  protected
    boolean    是否为保护分支
  created_at
    string    创建时间
  creator.id
    integer    **参数解释：**
    用户id。
  creator.name
    string    **参数解释：**
    用户名称。
  creator.username
    string    **参数解释：**
    用户名。
  creator.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  creator.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  creator.avatar_url
    string    用户头像url
  creator.avatar_path
    string    用户头像路径
  creator.email
    string    用户邮箱
  creator.name_cn
    string    用户中文名称
  creator.web_url
    string    用户个人首页
  creator.nick_name
    string    用户昵称
  creator.tenant_name
    string    租户名称
  creator.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  description
    string    分支描述
  create_source
    string    基于分支
  create_source_exists
    boolean    基于分支是否存在
  latest_pipeline.id
    integer    流水线ID
  latest_pipeline.web_url
    string    流水线链接
  latest_pipeline.sha
    string    commit id
  latest_pipeline.ref
    string    分支
  latest_pipeline.status
    string    流水线状态，pending为排队，running为运行中，success为成功，failed为失败，canceled为取消，skipped为跳过，timedout为超时
  opened_mr_count
    integer    该分支正在开启的合并请求个数
  diverging_commit_counts.behind
    integer    落后默认分支提交数量
  diverging_commit_counts.ahead
    integer    领先默认分支提交数量
```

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
