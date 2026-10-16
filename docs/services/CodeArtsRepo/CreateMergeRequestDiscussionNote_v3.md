# CreateMergeRequestDiscussionNote

回复MR检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/merge_requests/{{merge_request_iid}}/discussions/{{discussion_id}}/notes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --discussion_id
    required    string    path    评论id
  --merge_request_iid
    required    integer    path    合并请求iid
  --repository_id
    required    integer    path    仓库短id
  --body
    required    string    body    检视意见内容
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateMergeRequestDiscussionNote/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussionNote/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "body": "value"
  },
  "path": {
    "discussion_id": "value",
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussionNote/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.id
    integer    note id
  result.type
    string    note类型
  result.body
    string    检视意见内容
  result.attachment
    string    附件
  result.author.id
    integer    用户id
  result.author.name
    string    姓名
  result.author.username
    string    用户名
  result.author.state
    string    状态
  result.author.avatar_url
    string    头像url
  result.author.avatar_path
    string    头像路径
  result.author.email
    string    邮箱
  result.author.name_cn
    string    中文名
  result.author.web_url
    string    主页
  result.author.nick_name
    string    昵称
  result.author.tenant_name
    string    租户名称
  result.created_at
    string    创建时间
  result.updated_at
    string    更新时间
  result.system
    boolean    是否是系统生成的日志
  result.noteable_id
    integer    目标id
  result.noteable_type
    string    目标类型
  result.commit_id
    string    关联的提交id
  result.resolvable
    boolean    是否可解决
  result.is_reply
    boolean    是否是回复
  result.resolved_by.id
    integer    用户id
  result.resolved_by.name
    string    姓名
  result.resolved_by.username
    string    用户名
  result.resolved_by.state
    string    状态
  result.resolved_by.avatar_url
    string    头像url
  result.resolved_by.avatar_path
    string    头像路径
  result.resolved_by.email
    string    邮箱
  result.resolved_by.name_cn
    string    中文名
  result.resolved_by.web_url
    string    主页
  result.resolved_by.nick_name
    string    昵称
  result.resolved_by.tenant_name
    string    租户名称
  result.noteable_iid
    integer    目标iid
  result.discussion_id
    string    讨论id
  result.project
    string    所属项目
  result.diff_file
    string    变更文件
  result.diff
    string    变更内容
  result.archived
    boolean    是否存档
  result.review_categories
    string    检视意见分类
  result.review_categories_cn
    string    检视意见分类中文名
  result.review_categories_en
    string    检视意见分类英文名
  result.review_modules
    string    检视意见模块
  result.severity
    string    严重程度
  result.severity_cn
    string    严重程度中文名
  result.severity_en
    string    严重程度英文名
  result.file_path
    string    文件路径
  result.line
    string    行号
  result.assignee.id
    integer    用户id
  result.assignee.name
    string    姓名
  result.assignee.username
    string    用户名
  result.assignee.state
    string    状态
  result.assignee.avatar_url
    string    头像url
  result.assignee.avatar_path
    string    头像路径
  result.assignee.email
    string    邮箱
  result.assignee.name_cn
    string    中文名
  result.assignee.web_url
    string    主页
  result.assignee.nick_name
    string    昵称
  result.assignee.tenant_name
    string    租户名称
  result.proposer.id
    integer    用户id
  result.proposer.name
    string    姓名
  result.proposer.username
    string    用户名
  result.proposer.state
    string    状态
  result.proposer.avatar_url
    string    头像url
  result.proposer.avatar_path
    string    头像路径
  result.proposer.email
    string    邮箱
  result.proposer.name_cn
    string    中文名
  result.proposer.web_url
    string    主页
  result.proposer.nick_name
    string    昵称
  result.proposer.tenant_name
    string    租户名称
  result.position.base_sha
    string    源分支base提交节点
  result.position.start_sha
    string    目标分支最新提交节点
  result.position.head_sha
    string    源分支最新提交节点
  result.position.old_path
    string    修改前文件路径
  result.position.new_path
    string    修改后文件路径
  result.position.position_type
    string    变更类型
  result.position.old_line
    integer    修改前行号
  result.position.new_line
    integer    修改后行号
  result.resolved
    boolean    是否解决
  result.is_outdated
    boolean    是否过时
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "archived": false,
    "assignee": {
      "id": 1234,
      "name": "beta",
      "name_cn": "beta",
      "state": "active",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "author": {
      "id": 1234,
      "name": "beta",
      "name_cn": "beta",
      "state": "active",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "body": "检视意见内容",
    "created_at": "2023-06-01T17:05:12.000+08:00",
    "diff": "@@ -0,0 +1,0 @@\n+7\n",
    "diff_file": "7",
    "discussion_id": "8bbe6d4e797169c4c1ce56507fdf1abc11f95601",
    "id": 2111886200,
    "is_outdated": false,
    "is_reply": true,
    "noteable_id": 19387,
    "noteable_iid": 2,
    "noteable_type": "MergeRequest",
    "position": {
      "base_sha": "973bcc0211c32dbaa8473561c6767f74e1a81471",
      "head_sha": "f5bf0230f9b996ed6c0d64d2b2fef789d91b164c",
      "new_line": 1,
      "new_path": "7",
      "old_path": "7",
      "position_type": "text",
      "start_sha": "973bcc0211c32dbaa8473561c6767f74e1a81471"
    },
    "project": "DevOpsqlcylxm00004/project-test",
    "proposer": {
      "id": 1234,
      "name": "beta",
      "name_cn": "beta",
      "state": "active",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "resolvable": true,
    "resolved": false,
    "review_categories": "regulations",
    "review_categories_cn": "编程军规问题",
    "review_categories_en": "Regulations",
    "review_modules": "aaa,bbb",
    "severity": "suggestion",
    "severity_cn": "建议",
    "severity_en": "Suggestion",
    "system": false,
    "type": "DiffNote",
    "updated_at": "2023-06-01T17:05:12.000+08:00"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
