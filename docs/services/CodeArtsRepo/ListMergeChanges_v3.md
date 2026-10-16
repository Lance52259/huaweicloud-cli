# ListMergeChanges

获取变更文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    string    path    MR长id
  --repository_id
    required    integer    path    仓库主键id
  --commit_id
    optional    string    query    commit的id
  --file_path
    optional    string    query    文件路径
  --force_encode
    optional    boolean    query    是否需要编码
  --ignore_whitespace_change
    optional    boolean    query    是否无视空格
  --view
    optional    string    query    是否为建议视图
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeChanges/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeChanges/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": "value",
    "repository_id": 1
  },
  "query": {
    "commit_id": "value",
    "file_path": "value",
    "force_encode": true,
    "ignore_whitespace_change": true,
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeChanges/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    合并请求id
  result.iid
    integer    合并请求iid
  result.project_id
    integer    仓库id
  result.title
    string    合并请求标题
  result.description
    string    合并请求描述
  result.state
    string    合并请求状态
  result.created_at
    string    合并请求创建时间
  result.updated_at
    string    合并请求更新时间
  result.target_branch
    string    合并请求目标分支
  result.source_branch
    string    合并请求源分支
  result.user_notes_count
    integer    检视意见数量
  result.upvotes
    integer    upvotes
  result.downvotes
    integer    downvotes
  result.author.id
    number    用户id
  result.author.name
    string    用户名
  result.author.state
    string    用户状态
  result.author.username
    string    用户iamId
  result.author.name_cn
    string    用户别名
  result.author.avatar_url
    string    头像url
  result.author.email
    string    邮箱
  result.source_project_id
    integer    合并请求源仓库id
  result.target_project_id
    integer    合并请求目标仓库id
  result.labels.[N]
    array<string>    指定仓库的标签列表
  result.work_in_progress
    boolean    合并请求是否为wip状态
  result.merge_when_pipeline_succeeds
    boolean    合并请求是否开启流水线成功后自动合入
  result.merge_status
    string    合并请求合入状态
  result.sha
    string    合并请求的head sha
  result.should_remove_source_branch
    boolean    合并请求合入后是否应该移除源分支
  result.force_remove_source_branch
    boolean    合并请求合入后是否移除源分支
  result.web_url
    string    合并请求url
  result.squash
    boolean    合并请求是否开启squash合并
  result.merge_request_type
    string    合并请求类型
  result.subscribed
    boolean    是否订阅
  result.changes_count
    string    合并请求变更文件数量
  result.latest_build_started_at
    string    合并请求最新构建开始时间
  result.latest_build_finished_at
    string    合并请求最新构建结束时间
  result.first_deployed_to_production_at
    string    first deployed to production at
  result.pipeline.id
    integer    流水线id
  result.pipeline.web_url
    string    流水线url
  result.pipeline.sha
    string    流水线关联sha值
  result.pipeline.ref
    string    流水线ref
  result.pipeline.status
    string    流水线状态
  result.diff_refs.base_sha
    string    base sha
  result.diff_refs.head_sha
    string    head sha
  result.diff_refs.start_sha
    string    start sha
  result.merge_error
    string    合并请求操作错误信息
  result.rebase_in_progress
    boolean    合并请求是否rebase中
  result.diverged_commits_count
    integer    合并请求落后提交数量
  result.user.can_merge
    boolean    当前用户是否可合入
  result.added_lines
    integer    合并请求增加行数
  result.removed_lines
    integer    合并请求删除行数
  result.changes.[N].content_sha
    string    合并请求head sha
  result.changes.[N].submodule
    boolean    是否为submodule
  result.changes.[N].expanded
    boolean    内容是否扩展
  result.changes.[N].diff_refs.base_sha
    string    base sha
  result.changes.[N].diff_refs.head_sha
    string    head sha
  result.changes.[N].diff_refs.start_sha
    string    start sha
  result.changes.[N].mode_changed
    boolean    mode是否修改
  result.changes.[N].file_type
    string    文件类型
  result.changes.[N].old_path
    string    旧路径
  result.changes.[N].new_path
    string    新路径
  result.changes.[N].a_mode
    string    旧mode
  result.changes.[N].b_mode
    string    新mode
  result.changes.[N].file_path
    string    文件路径
  result.changes.[N].new_file
    boolean    是否为新增文件
  result.changes.[N].renamed_file
    boolean    是否为重命名文件
  result.changes.[N].deleted_file
    boolean    是否为删除文件
  result.changes.[N].diff
    string    文件变更内容
  result.changes.[N].binary
    boolean    是否为二进制文件
  result.changes.[N].too_large
    boolean    是否过大
  result.changes.[N].collapsed
    boolean    是否折叠
  result.changes.[N].line_count.[N]
    array<integer>    单个文件可取行数范围
  result.changes.[N].added_lines
    integer    新增行数
  result.changes.[N].removed_lines
    integer    删除行数
  result.changes.[N].blob_id
    string    文件blob_id
  result.source_project.id
    integer    项目id
  result.source_project.description
    string    项目描述
  result.source_project.name
    string    项目名称
  result.source_project.name_with_namespace
    string    项目名称
  result.source_project.path
    string    项目路径
  result.source_project.path_with_namespace
    string    项目路径
  result.source_project.develop_mode
    string    开发模式
  result.source_project.created_at
    string    创建时间
  result.source_project.updated_at
    string    更新时间
  result.source_project.archived
    boolean    是否归档
  result.source_project.is_kia
    boolean    是否为kia仓
  result.source_project.ssh_url_to_repo
    string    项目url
  result.source_project.http_url_to_repo
    string    项目url
  result.source_project.web_url
    string    项目url
  result.source_project.readme_url
    string    项目readme url
  result.source_project.product_id
    string    product id
  result.source_project.product_name
    string    product name
  result.source_project.member_mgnt_mode
    integer    member mgnt mode
  result.source_project.visibility
    string    visibility
  result.source_project.namespace.id
    integer    namespace id
  result.source_project.namespace.name
    string    namespace name
  result.source_project.namespace.path
    string    namespace path
  result.source_project.namespace.develop_mode
    string    namespace 开发模式
  result.source_project.namespace.region
    string    namespace region
  result.source_project.namespace.cell
    string    namespace cell
  result.source_project.namespace.kind
    string    namespace kind
  result.source_project.namespace.full_path
    string    namespace full path
  result.source_project.namespace.full_name
    string    namespace full name
  result.source_project.namespace.parent_id
    integer    namespace parent id
  result.source_project.namespace.visibility_level
    integer    namespace visibility level
  result.source_project.namespace.enable_file_control
    boolean    namespace file control enable
  result.source_project.namespace.owner_id
    integer    namespace owner id
  result.source_project.repo_type
    string    项目类型
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "added_lines": "5,",
      "author": [
        {
          "id": 6916,
          "name": "Online_L0_CodeHub",
          "name_cn": "Online_L0_CodeHub",
          "state": "active",
          "username": "5cb39fe67a2b465283c1463a87274980"
        }
      ],
      "changes": [],
      "changes_count": "1",
      "created_at": "2024-03-24T11:29:56.000+08:00",
      "description": "merge \"1\" into \"master\"\n新建文件 111",
      "diff_refs": [
        {
          "base_sha": "ca4cf1a049e286032b25e1604f44f2969818b3f5",
          "head_sha": "43b573473948e13934379993943ac5deea7cd391",
          "start_sha": "ca4cf1a049e286032b25e1604f44f2969818b3f5"
        }
      ],
      "downvotes": 0,
      "force_remove_source_branch": false,
      "id": 42466,
      "iid": 2,
      "labels": [],
      "merge_request_type": "MergeRequest",
      "merge_status": "can_be_merged",
      "merge_when_pipeline_succeeds": false,
      "project_id": 892155,
      "removed_lines": "0,",
      "sha": "43b573473948e13934379993943ac5deea7cd391",
      "should_remove_source_branch": false,
      "source_branch": "1",
      "source_project_id": 892155,
      "squash": false,
      "state": "opened",
      "subscribed": true,
      "target_branch": "master",
      "target_project_id": 892155,
      "time_stats": [
        {
          "total_time_spent": 0
        }
      ],
      "title": "新建文件 111",
      "updated_at": "2024-04-10T17:34:06.000+08:00",
      "upvotes": 0,
      "user": [
        {
          "can_merge": true
        }
      ],
      "user_notes_count": 2,
      "web_url": "https://test.com/dcf7e8cde4474a4e8219921f564c32d6/test_no_readme/merge_requests/2",
      "work_in_progress": false
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
