# ListPersonalRecentPushEvents

查询当前最近前N条提交动态

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/recent-push-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    optional    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **取值范围：**
    字符串长度32。
  --size
    optional    integer    query    **参数解释：**
    获取数量。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListPersonalRecentPushEvents/v4 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].author.id
    integer    **参数解释：**
    用户id。
    **约束限制：**
    不涉及。
  [N].author.username
    string    **参数解释：**
    用户名。
    **约束限制：**
    不涉及。
  [N].repository.id
    integer    **参数解释：**
    仓库ID。
  [N].repository.description
    string    **参数解释：**
    仓库描述信息。
  [N].repository.name
    string    **参数解释：**
    仓库名称。
  [N].repository.name_with_namespace
    string    **参数解释：**
    仓库完整名称。
  [N].repository.path
    string    **参数解释：**
    仓库路径。
  [N].repository.path_with_namespace
    string    **参数解释：**
    仓库完整路径。
  [N].repository.created_at
    string    **参数解释：**
    创建时间。
  [N].repository.updated_at
    string    **参数解释：**
    更新时间。
  [N].repository.archived
    boolean    **参数解释：**
    是否归档。
  [N].repository.ssh_url_to_repo
    string    **参数解释：**
    仓库ssh地址。
  [N].repository.http_url_to_repo
    string    **参数解释：**
    仓库http地址。
  [N].repository.project_id
    string    **参数解释：**
    仓库所属项目ID。
  [N].repository.project_name
    string    **参数解释：**
    仓库所属项目名称。
  [N].repository.develop_mode
    string    **参数解释：**
    仓库开发模式。
    **取值范围：**
    - normal
    - CR
  [N].repository.moderation_result
    boolean    **参数解释：**
    审核状态。
  [N].push_data.commit_count
    integer    **参数解释：**
    提交数量。
  [N].push_data.action
    string    **参数解释：**
    操作类型。
  [N].push_data.ref_type
    string    **参数解释：**
    ref类型。
  [N].push_data.commit_from
    string    **参数解释：**
    源Commit。
  [N].push_data.commit_to
    string    **参数解释：**
    目标Commit。
  [N].push_data.ref
    string    **参数解释：**
    分支。
  [N].push_data.commit_title
    string    **参数解释：**
    提交标题。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "author": {
      "id": 9124,
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "created_at": "2025-08-21T16:26:40+08:00",
    "push_data": {
      "action": "created",
      "commit_count": 1,
      "commit_from": null,
      "commit_title": "Initial commit",
      "commit_to": "a05a676d75dd58499f2b2e2d2c9f72aa4ba5d715",
      "ref": "master",
      "ref_type": "branch"
    },
    "repository": {
      "archived": false,
      "created_at": "2025-08-21T16:26:35+08:00",
      "description": "",
      "develop_mode": "CR",
      "http_url_to_repo": "https:/test.com/75f271c4b55545ba9c65ab37206eb968/123111.git",
      "id": 2112044670,
      "moderation_result": true,
      "name": "123111",
      "name_with_namespace": "75f271c4b55545ba9c65ab37206eb968 / group1 / 123111",
      "path": "123111",
      "path_with_namespace": "75f271c4b55545ba9c65ab37206eb968/123111",
      "project_id": "75f271c4b55545ba9c65ab37206eb968",
      "project_name": "test",
      "ssh_url_to_repo": "git@test.com:75f271c4b55545ba9c65ab37206eb968/123111.git",
      "updated_at": "2025-08-21T16:26:35+08:00"
    }
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
