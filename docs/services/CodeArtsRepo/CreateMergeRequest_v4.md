# CreateMergeRequest

创建合并请求

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/repositories/{{repository_id}}/merge-requests`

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
  --source_branch
    required    string    body    源分支
  --target_branch
    required    string    body    目标分支
  --title
    required    string    body    合并请求标题
  --approval_approvers_ids
    optional    string    body    审核人ids，使用逗号分隔
  --approval_reviewer_ids
    optional    string    body    审核模式检视人ids，使用逗号分隔
  --assignee_ids
    optional    string    body    合并人ids，使用逗号分隔
  --description
    optional    string    body    合并请求描述
  --force_remove_source_branch
    optional    boolean    body    合入后自动删除源分支
  --is_use_temp_branch
    optional    boolean    body    使用临时分支创建合并请求
  --labels
    optional    object    body    标签名称，使用逗号分隔
  --milestone_id
    optional    integer    body    里程碑id
  --only_assignee_can_merge
    optional    boolean    body    只有合并人允许合入
  --reviewer_ids
    optional    string    body    打分模式评审人ids，使用逗号分隔
  --squash
    optional    boolean    body    压缩合并
  --squash_commit_message
    optional    string    body    压缩合并信息
  --target_repository_id
    optional    integer    body    目标仓库id
  --work_item_ids.[N]
    optional    array<string>    body    e2e单号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateMergeRequest/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approval_approvers_ids": "string",
    "approval_reviewer_ids": "string",
    "assignee_ids": "string",
    "description": "string",
    "force_remove_source_branch": true,
    "is_use_temp_branch": true,
    "labels": {},
    "milestone_id": 0,
    "only_assignee_can_merge": true,
    "reviewer_ids": "string",
    "source_branch": "string",
    "squash": true,
    "squash_commit_message": "string",
    "target_branch": "string",
    "target_repository_id": 0,
    "title": "string",
    "work_item_ids": [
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
hcloud CodeArtsRepo CreateMergeRequest/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    合并请求id
  iid
    integer    合并请求iid
  repository_id
    integer    目标仓库id
  title
    string    合并请求标题
  description
    string    合并请求描述
  state
    string    合并请求状态
  created_at
    string    创建时间
  updated_at
    string    更新时间
  source_branch
    string    源分支
  target_branch
    string    目标分支
  is_source_branch_protected
    boolean    源分支是否为保护分支
  is_source_branch_default
    boolean    源分支是否为默认分支
  devcloud_source_branch
    string    源分支
  upvotes
    integer    MR点赞数
  downvotes
    integer    MR倒赞数
  author.id
    integer    用户id
  author.name
    string    名称
  author.username
    string    用户名称
  author.state
    string    状态
  author.avatar_url
    string    头像url
  author.web_url
    string    主页url
  author.nick_name
    string    用户昵称
  author.tenant_name
    string    租户名称
  author.has_permission
    boolean    **参数解释：**
    是否有相关权限。
    **取值范围：**
    true：有权限。
    false：没权限。
  assignee.id
    integer    用户id
  assignee.name
    string    名称
  assignee.username
    string    用户名称
  assignee.state
    string    状态
  assignee.avatar_url
    string    头像url
  assignee.web_url
    string    主页url
  assignee.nick_name
    string    用户昵称
  assignee.tenant_name
    string    租户名称
  assignee.has_permission
    boolean    **参数解释：**
    是否有相关权限。
    **取值范围：**
    true：有权限。
    false：没权限。
  source_repository_id
    integer    源仓库id
  target_repository_id
    integer    目标仓库id
  source_project_id
    string    源项目id
  target_project_id
    string    目标项目id
  labels.[N]
    array<object>    标签
  work_in_progress
    boolean    WIP状态
  milestone.id
    integer    里程碑id
  milestone.iid
    integer    里程碑iid
  milestone.repository_id
    integer    仓库id
  milestone.title
    string    里程碑标题
  milestone.description
    string    里程碑描述
  milestone.state
    string    状态
  milestone.created_at
    string    创建时间
  milestone.updated_at
    string    更新时间
  milestone.due_date
    string    到期时间
  milestone.start_date
    string    开始时间
  milestone.repository_path
    string    仓库路径
  milestone.web_url
    string    主页url
  merge_when_build_succeeds
    boolean    流水线成功后自动合入
  merge_status
    string    可合并状态
  sha
    string    当前合并请求最新commit
  merge_commit_sha
    string    合入commit节点
  subscribed
    boolean    订阅
  merged_by.id
    integer    用户id
  merged_by.name
    string    名称
  merged_by.username
    string    用户名称
  merged_by.state
    string    状态
  merged_by.avatar_url
    string    头像url
  merged_by.web_url
    string    主页url
  merged_by.nick_name
    string    用户昵称
  merged_by.tenant_name
    string    租户名称
  merged_by.has_permission
    boolean    **参数解释：**
    是否有相关权限。
    **取值范围：**
    true：有权限。
    false：没权限。
  merged_at
    string    合并时间
  closed_by.id
    integer    用户id
  closed_by.name
    string    名称
  closed_by.username
    string    用户名称
  closed_by.state
    string    状态
  closed_by.avatar_url
    string    头像url
  closed_by.web_url
    string    主页url
  closed_by.nick_name
    string    用户昵称
  closed_by.tenant_name
    string    租户名称
  closed_by.has_permission
    boolean    **参数解释：**
    是否有相关权限。
    **取值范围：**
    true：有权限。
    false：没权限。
  closed_at
    string    关闭时间
  user_notes_count
    integer    检视意见数量
  should_remove_source_branch
    boolean    是否需要删除源分支
  force_remove_source_branch
    boolean    合入后删除源分支
  web_url
    string    主页url
  merge_request_diff.id
    integer    合并请求diff id
  merge_request_diff.state
    string    状态
  merge_request_diff.merge_request_id
    integer    合并请求id
  merge_request_diff.created_at
    string    创建时间
  merge_request_diff.updated_at
    string    更新时间
  merge_request_diff.base_commit_sha
    string    base commit节点
  merge_request_diff.real_size
    string    diff文件数量
  merge_request_diff.head_commit_sha
    string    head commit节点
  merge_request_diff.start_commit_sha
    string    start commit节点
  merge_request_diff.commits_count
    integer    commit数量
  merge_request_diff.external_diff
    string    外部diff文件
  merge_request_diff.external_diff_store
    integer    外部差异存储
  merge_request_diff.stored_externally
    boolean    是否外部存储
  merge_request_diff.added_lines
    integer    新增行数
  merge_request_diff.removed_lines
    integer    删除行数
  merge_request_reviewers_count
    integer    评审人数量
  merge_request_review_count
    integer    打分
  merge_request_reviewer_list.[N].id
    integer    评审人id
  merge_request_reviewer_list.[N].username
    string    评审人名称
  merge_request_reviewer_list.[N].name
    string    评审人名称
  merge_request_reviewer_list.[N].nick_name
    string    评审人昵称
  merge_request_reviewer_list.[N].state
    boolean    评审人状态
  merge_request_reviewer_list.[N].score
    integer    打分
  merge_request_reviewer_list.[N].tenant_name
    string    租户名称
  merge_request_assignee_list.[N].id
    integer    用户id
  merge_request_assignee_list.[N].name
    string    名称
  merge_request_assignee_list.[N].username
    string    用户名称
  merge_request_assignee_list.[N].state
    string    状态
  merge_request_assignee_list.[N].avatar_url
    string    头像url
  merge_request_assignee_list.[N].web_url
    string    主页url
  merge_request_assignee_list.[N].nick_name
    string    用户昵称
  merge_request_assignee_list.[N].tenant_name
    string    租户名称
  merge_request_assignee_list.[N].has_permission
    boolean    **参数解释：**
    是否有相关权限。
    **取值范围：**
    true：有权限。
    false：没权限。
  notes
    integer    检视意见
  codecheck_state
    integer    代码检查状态
  codecheck_defect_count
    integer    代码检查问题数
  merge_request_related_work_items.[N].id
    integer    关联id
  merge_request_related_work_items.[N].user_id
    string    用户id
  merge_request_related_work_items.[N].repo_id
    integer    仓库id
  merge_request_related_work_items.[N].merge_request_id
    integer    合并请求id
  merge_request_related_work_items.[N].target_branch
    string    目标分支
  merge_request_related_work_items.[N].source_branch
    string    源分支
  merge_request_related_work_items.[N].merge_request_title
    string    合并请求标题
  merge_request_related_work_items.[N].merge_request_url
    string    合并请求url
  merge_request_related_work_items.[N].merge_request_state
    string    合并请求状态
  merge_request_related_work_items.[N].related_id
    string    关联单id
  merge_request_related_work_items.[N].related_title
    string    关联单标题
  merge_request_related_work_items.[N].related_url
    string    关联单url
  merge_request_related_work_items.[N].result
    integer    关联结果
  merge_request_related_work_items.[N].message
    string    关联结果信息
  merge_request_related_work_items.[N].create_at
    string    创建时间
  merge_request_related_work_items.[N].update_at
    string    更新时间
  merge_request_related_work_items.[N].subject
    string    话题
  merge_request_related_work_items.[N].tracker
    object    跟单人
  merge_request_related_work_items.[N].status
    object    状态
  diverged_commits_count
    integer    源分支落后commit数
  moderation_result
    boolean    送审结果
  moderation_time
    integer    送审时间时间戳
  moderation_status
    integer    送审状态码
  is_use_temp_branch
    boolean    是否使用临时分支
  only_assignee_can_merge
    boolean    只有合并人允许合入
  approval_merge_request_approvers.[N].id
    integer    用户id
  approval_merge_request_approvers.[N].username
    string    用户名称
  approval_merge_request_approvers.[N].name
    string    用户名称
  approval_merge_request_approvers.[N].nick_name
    string    用户昵称
  approval_merge_request_approvers.[N].name_cn
    string    中文名称
  approval_merge_request_approvers.[N].email
    string    电子邮箱
  approval_merge_request_approvers.[N].state
    string    状态
  approval_merge_request_approvers.[N].updated_at
    string    更新时间
  approval_merge_request_approvers.[N].avatar_url
    string    头像url
  approval_merge_request_approvers.[N].tenant_name
    string    租户名称
  approval_merge_request_approvers.[N].approver_comment
    string    审核意见
  review_mode
    string    合并请求模式
  squash
    boolean    squash合入
  squash_commit_message
    string    squash提交信息
  rebase_in_progress
    boolean    是否正在rebase
  source_repository.id
    integer    仓库id
  source_repository.description
    string    仓库描述信息
  source_repository.name
    string    仓库名称
  source_repository.name_with_namespace
    string    组织名/组织名.../仓库名
  source_repository.path
    string    仓库路径
  source_repository.path_with_namespace
    string    仓库完整路径
  source_repository.created_at
    string    创建时间
  source_repository.updated_at
    string    更新时间
  source_repository.archived
    boolean    是否归档
  source_repository.is_kia
    boolean    是否机密
  source_repository.ssh_url_to_repo
    string    仓库ssh地址
  source_repository.http_url_to_repo
    string    仓库http地址
  source_repository.web_url
    string    仓库页面链接
  source_repository.readme_url
    string    仓库readme文件链接
  source_repository.project_id
    string    项目id
  source_repository.project_name
    string    项目名称
  source_repository.develop_mode
    string    仓库开发模式：normal、CR
  source_repository.moderation_result
    boolean    审核状态
  target_repository.id
    integer    仓库id
  target_repository.description
    string    仓库描述信息
  target_repository.name
    string    仓库名称
  target_repository.name_with_namespace
    string    组织名/组织名.../仓库名
  target_repository.path
    string    仓库路径
  target_repository.path_with_namespace
    string    仓库完整路径
  target_repository.created_at
    string    创建时间
  target_repository.updated_at
    string    更新时间
  target_repository.archived
    boolean    是否归档
  target_repository.is_kia
    boolean    是否机密
  target_repository.ssh_url_to_repo
    string    仓库ssh地址
  target_repository.http_url_to_repo
    string    仓库http地址
  target_repository.web_url
    string    仓库页面链接
  target_repository.readme_url
    string    仓库readme文件链接
  target_repository.project_id
    string    项目id
  target_repository.project_name
    string    项目名称
  target_repository.develop_mode
    string    仓库开发模式：normal、CR
  target_repository.moderation_result
    boolean    审核状态
  is_source_branch_exist
    boolean    源分支是否存在
  merge_request_type
    string    合并请求类型
  topic
    string    合并请求关联主题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approval_merge_request_approvers": [],
  "author": {
    "avatar_url": null,
    "id": 1130646,
    "name": "example_name",
    "nick_name": "example_name",
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-08-14T14:17:39+08:00",
  "description": "merge \\asfd\\ into \\master\\\\n更新 README.md",
  "devcloud_source_branch": "asfd",
  "diverged_commits_count": 0,
  "force_remove_source_branch": false,
  "id": 1242586,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "labels": [],
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "commits_count": 1,
    "created_at": "2024-08-14T14:17:39+08:00",
    "external_diff": "diff-1286204",
    "external_diff_store": 1,
    "head_commit_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
    "id": 1286204,
    "merge_request_id": 1242586,
    "real_size": 1,
    "removed_lines": 1,
    "start_commit_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-08-14T14:17:39+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "review_mode": "approval",
  "sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
  "source_branch": "asfd",
  "source_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "source_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "source_repository_id": 2663641,
  "squash": false,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "07c8683c4bb0445393c5eab0ea354003",
  "target_repository": {
    "archived": false,
    "created_at": "2024-08-05T11:32:27+08:00",
    "description": null,
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "id": 2663641,
    "is_kia": false,
    "moderation_result": true,
    "name": "mr_test",
    "name_with_namespace": "07c8683c4bb0445393c5eab0ea354003 / mr_test",
    "path": "mr_test",
    "path_with_namespace": "07c8683c4bb0445393c5eab0ea354003/mr_test",
    "project_id": "07c8683c4bb0445393c5eab0ea354003",
    "project_name": "sll_test",
    "ssh_url_to_repo": "git@example.com:07c8683c4bb0445393c5eab0ea354003/mr_test.git",
    "updated_at": "2024-08-05T11:32:27+08:00",
    "web_url": "https://example.com/07c8683c4bb0445393c5eab0ea354003/mr_test"
  },
  "target_repository_id": 2663641,
  "title": "更新 README.md",
  "updated_at": "2025-01-06T15:38:31+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2663641/1/mergedetail?source\\u003dasfd\\u0026target\\u003dmaster",
  "work_in_progress": false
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
