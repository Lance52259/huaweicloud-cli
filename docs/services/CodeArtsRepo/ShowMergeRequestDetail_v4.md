# ShowMergeRequestDetail

获取MR详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowMergeRequestDetail/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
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
  review_mode
    string    检视模式
  squash
    boolean    squash合入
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
  approval_merge_request_reviewers.[N].id
    integer    用户id
  approval_merge_request_reviewers.[N].username
    string    用户名称
  approval_merge_request_reviewers.[N].name
    string    用户名称
  approval_merge_request_reviewers.[N].nick_name
    string    用户昵称
  approval_merge_request_reviewers.[N].name_cn
    string    中文名称
  approval_merge_request_reviewers.[N].email
    string    电子邮箱
  approval_merge_request_reviewers.[N].state
    string    状态
  approval_merge_request_reviewers.[N].updated_at
    string    更新时间
  approval_merge_request_reviewers.[N].avatar_url
    string    头像url
  approval_merge_request_reviewers.[N].tenant_name
    string    租户名称
  approval_merge_request_reviewers.[N].approver_comment
    string    审核意见
  topic
    string    MR主题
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
    boolean    源分支存在
  merge_request_type
    string    合并请求类型
  squash_commit_message
    string    squash提交信息
  auto_merge
    boolean    自动合入
  merge_error
    string    MR原始错误信息
  json_merge_error.merge_user_name
    string    合并人名字
  json_merge_error.merge_start_time
    string    合入时间
  json_merge_error.error_title
    string    错误标题
  json_merge_error.http_code_status
    string    状态码
  json_merge_error.error_code
    string    错误码
  json_merge_error.error_message
    string    错误信息
  rebase_in_progress
    boolean    是否正在rebase
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approval_merge_request_approvers": [],
  "approval_merge_request_reviewers": [],
  "author": {
    "avatar_url": "",
    "id": 9124,
    "name": "example_name",
    "nick_name": "dev",
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "auto_merge": false,
  "closed_at": null,
  "closed_by": null,
  "codecheck_defect_count": 0,
  "codecheck_state": 7,
  "created_at": "2024-11-30T17:47:53+08:00",
  "description": "merge \"ddd\" into \"master\"\n新建文件 d",
  "devcloud_source_branch": "ddd",
  "diverged_commits_count": 6,
  "force_remove_source_branch": false,
  "id": 47858,
  "iid": 1,
  "is_source_branch_exist": true,
  "is_source_branch_protected": false,
  "is_use_temp_branch": false,
  "json_merge_error": null,
  "labels": [],
  "merge_commit_sha": null,
  "merge_error": null,
  "merge_request_assignee_list": [],
  "merge_request_diff": {
    "added_lines": 1,
    "base_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "commits_count": 1,
    "created_at": "2024-11-30T17:47:53+08:00",
    "external_diff": "diff-70760",
    "external_diff_store": 1,
    "head_commit_sha": "4f14849504009dd415b288f7ab21420933ecb516",
    "id": 70760,
    "merge_request_id": 47858,
    "real_size": "1",
    "removed_lines": 0,
    "start_commit_sha": "c4f7b1bed9a869f64c90050311fad29ad4e40eb4",
    "state": "collected",
    "stored_externally": true,
    "updated_at": "2024-11-30T17:47:53+08:00"
  },
  "merge_request_related_work_items": [],
  "merge_request_review_count": 0,
  "merge_request_reviewer_list": [],
  "merge_request_reviewers_count": 0,
  "merge_request_type": "MergeRequest",
  "merge_status": "can_be_merged",
  "merge_when_build_succeeds": false,
  "merged_at": null,
  "merged_by": null,
  "milestone": null,
  "moderation_result": true,
  "moderation_status": 0,
  "moderation_time": 0,
  "notes": 0,
  "rebase_in_progress": false,
  "repository_id": 2111983939,
  "review_mode": "approval",
  "sha": "4f14849504009dd415b288f7ab21420933ecb516",
  "source_branch": "ddd",
  "source_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "source_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "source_repository_id": 2111983939,
  "squash": false,
  "squash_commit_message": null,
  "state": "opened",
  "subscribed": true,
  "target_branch": "master",
  "target_project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
  "target_repository": {
    "archived": false,
    "created_at": "2024-11-30T17:46:46+08:00",
    "description": "ddd",
    "develop_mode": "normal",
    "http_url_to_repo": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "id": 2111983939,
    "is_kia": false,
    "moderation_result": true,
    "name": "dddd",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / dddd",
    "path": "dddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/dddd",
    "project_id": "3e1f6634946144c2b1ccb46fb8152b8f",
    "project_name": null,
    "readme_url": null,
    "ssh_url_to_repo": "git@example.com:3e1f6634946144c2b1ccb46fb8152b8f/dddd.git",
    "updated_at": "2024-11-30T17:46:46+08:00",
    "web_url": "https://example.com/3e1f6634946144c2b1ccb46fb8152b8f/dddd"
  },
  "target_repository_id": 2111983939,
  "title": "新建文件 d",
  "topic": null,
  "updated_at": "2025-03-06T17:43:39+08:00",
  "user_notes_count": 0,
  "web_url": "https://example.com/********/2111983939/1/mergedetail?source=ddd\u0026target=master",
  "work_in_progress": false
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000002",
  "error_msg": "认证信息无法识别"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
