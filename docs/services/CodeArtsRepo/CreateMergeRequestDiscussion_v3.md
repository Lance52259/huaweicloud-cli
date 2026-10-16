# CreateMergeRequestDiscussion

创建MR检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/merge_requests/{{merge_request_iid}}/discussions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    合并请求iid
  --repository_id
    required    integer    path    仓库短id
  --body
    required    string    body    检视意见内容
  --assignee_id
    optional    string    body    指派人id
  --position.base_sha
    optional    string    body    源分支base提交节点
  --position.head_sha
    optional    string    body    源分支最新提交节点
  --position.new_line
    optional    integer    body    修改后行号
  --position.new_path
    optional    string    body    修改后文件路径
  --position.old_line
    optional    integer    body    修改前行号
  --position.old_path
    optional    string    body    修改前文件路径
  --position.position_type
    optional    string    body    变更类型
  --position.start_sha
    optional    string    body    目标分支最新提交节点
  --proposer_id
    optional    string    body    提出人id
  --review_categories
    optional    string    body    检视意见分类
  --review_modules
    optional    string    body    检视意见模块
  --severity
    optional    string    body    严重程度
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateMergeRequestDiscussion/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "assignee_id": "value",
    "body": "value",
    "position": {
      "base_sha": "value",
      "head_sha": "value",
      "new_line": 1,
      "new_path": "value",
      "old_line": 1,
      "old_path": "value",
      "position_type": "value",
      "start_sha": "value"
    },
    "proposer_id": "value",
    "review_categories": "value",
    "review_modules": "value",
    "severity": "value"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    评论id
  result.individual_note
    boolean    individual_note
  result.notes.[N].id
    integer    note id
  result.notes.[N].type
    string    note类型
  result.notes.[N].body
    string    检视意见内容
  result.notes.[N].attachment
    string    附件
  result.notes.[N].author.id
    integer    用户id
  result.notes.[N].author.name
    string    姓名
  result.notes.[N].author.username
    string    用户名
  result.notes.[N].author.state
    string    状态
  result.notes.[N].author.avatar_url
    string    头像url
  result.notes.[N].author.avatar_path
    string    头像路径
  result.notes.[N].author.email
    string    邮箱
  result.notes.[N].author.name_cn
    string    中文名
  result.notes.[N].author.web_url
    string    主页
  result.notes.[N].author.nick_name
    string    昵称
  result.notes.[N].author.tenant_name
    string    租户名称
  result.notes.[N].created_at
    string    创建时间
  result.notes.[N].updated_at
    string    更新时间
  result.notes.[N].system
    boolean    是否是系统生成的日志
  result.notes.[N].noteable_id
    integer    目标id
  result.notes.[N].noteable_type
    string    目标类型
  result.notes.[N].commit_id
    string    关联的提交id
  result.notes.[N].resolvable
    boolean    是否可解决
  result.notes.[N].is_reply
    boolean    是否是回复
  result.notes.[N].resolved_by.id
    integer    用户id
  result.notes.[N].resolved_by.name
    string    姓名
  result.notes.[N].resolved_by.username
    string    用户名
  result.notes.[N].resolved_by.state
    string    状态
  result.notes.[N].resolved_by.avatar_url
    string    头像url
  result.notes.[N].resolved_by.avatar_path
    string    头像路径
  result.notes.[N].resolved_by.email
    string    邮箱
  result.notes.[N].resolved_by.name_cn
    string    中文名
  result.notes.[N].resolved_by.web_url
    string    主页
  result.notes.[N].resolved_by.nick_name
    string    昵称
  result.notes.[N].resolved_by.tenant_name
    string    租户名称
  result.notes.[N].noteable_iid
    integer    目标iid
  result.notes.[N].discussion_id
    string    讨论id
  result.notes.[N].project
    string    所属项目
  result.notes.[N].diff_file
    string    变更文件
  result.notes.[N].diff
    string    变更内容
  result.notes.[N].archived
    boolean    是否存档
  result.notes.[N].review_categories
    string    检视意见分类
  result.notes.[N].review_categories_cn
    string    检视意见分类中文名
  result.notes.[N].review_categories_en
    string    检视意见分类英文名
  result.notes.[N].review_modules
    string    检视意见模块
  result.notes.[N].severity
    string    严重程度
  result.notes.[N].severity_cn
    string    严重程度中文名
  result.notes.[N].severity_en
    string    严重程度英文名
  result.notes.[N].file_path
    string    文件路径
  result.notes.[N].line
    string    行号
  result.notes.[N].assignee.id
    integer    用户id
  result.notes.[N].assignee.name
    string    姓名
  result.notes.[N].assignee.username
    string    用户名
  result.notes.[N].assignee.state
    string    状态
  result.notes.[N].assignee.avatar_url
    string    头像url
  result.notes.[N].assignee.avatar_path
    string    头像路径
  result.notes.[N].assignee.email
    string    邮箱
  result.notes.[N].assignee.name_cn
    string    中文名
  result.notes.[N].assignee.web_url
    string    主页
  result.notes.[N].assignee.nick_name
    string    昵称
  result.notes.[N].assignee.tenant_name
    string    租户名称
  result.notes.[N].proposer.id
    integer    用户id
  result.notes.[N].proposer.name
    string    姓名
  result.notes.[N].proposer.username
    string    用户名
  result.notes.[N].proposer.state
    string    状态
  result.notes.[N].proposer.avatar_url
    string    头像url
  result.notes.[N].proposer.avatar_path
    string    头像路径
  result.notes.[N].proposer.email
    string    邮箱
  result.notes.[N].proposer.name_cn
    string    中文名
  result.notes.[N].proposer.web_url
    string    主页
  result.notes.[N].proposer.nick_name
    string    昵称
  result.notes.[N].proposer.tenant_name
    string    租户名称
  result.notes.[N].position.base_sha
    string    源分支base提交节点
  result.notes.[N].position.start_sha
    string    目标分支最新提交节点
  result.notes.[N].position.head_sha
    string    源分支最新提交节点
  result.notes.[N].position.old_path
    string    修改前文件路径
  result.notes.[N].position.new_path
    string    修改后文件路径
  result.notes.[N].position.position_type
    string    变更类型
  result.notes.[N].position.old_line
    integer    修改前行号
  result.notes.[N].position.new_line
    integer    修改后行号
  result.notes.[N].resolved
    boolean    是否解决
  result.notes.[N].is_outdated
    boolean    是否过时
  result.project_id
    integer    仓库id
  result.noteable_type
    string    目标类型
  result.commit_id
    string    关联的提交id
  result.project_full_path
    string    仓库路径
  result.a_mode
    string    变更前文件模式
  result.b_mode
    string    变更后文件模式
  result.deleted_file
    boolean    此次变更是否删除文件
  result.new_file
    boolean    此次变更是否新增文件
  result.resolved
    boolean    检视意见是否解决
  result.archived
    boolean    检视意见是否存档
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
  result.merge_request_version_params.diff_id
    integer    MR最新变更id
  result.merge_request_version_params.start_sha
    string    目标分支最新提交
  result.merge_request_version_params.commit_id
    string    源分支最新提交
  result.diff_file
    string    变更文件
  result.added_lines
    integer    新增行数
  result.removed_lines
    integer    删除行数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "a_mode": "0",
    "added_lines": 1,
    "archived": false,
    "assignee": {
      "id": 1234,
      "name": "beta",
      "name_cn": "beta",
      "state": "active",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "b_mode": "100644",
    "deleted_file": false,
    "diff_file": "@@ -0,0 +1,0 @@\n+7\n",
    "id": "b7d95c35c08e0b328bfbafd45408bd2ac28b73f9",
    "individual_note": false,
    "new_file": true,
    "noteable_type": "MergeRequest",
    "notes": [
      {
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
        "system": false,
        "type": "DiffNote",
        "updated_at": "2023-06-01T17:05:12.000+08:00"
      }
    ],
    "project_full_path": "DevOpsqlcylxm00004/project-test",
    "project_id": 2111699786,
    "proposer": {
      "id": 1234,
      "name": "beta",
      "name_cn": "beta",
      "state": "active",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "removed_lines": 0,
    "resolved": false,
    "review_categories": "regulations",
    "review_categories_cn": "编程军规问题",
    "review_categories_en": "Regulations",
    "review_modules": "aaa,bbb",
    "severity": "suggestion",
    "severity_cn": "建议",
    "severity_en": "Suggestion"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
