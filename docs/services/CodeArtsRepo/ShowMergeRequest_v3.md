# ShowMergeRequest

获取仓库合并请求详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge_request/{{merge_request_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_id
    required    integer    path    合并请求id
  --repository_id
    required    integer    path    仓库短id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowMergeRequest/v3 --cli-profile=profileName --merge_request_id=1 --repository_id=1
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
  result.approval_merge_request_approvers.[N].id
    number    用户id
  result.approval_merge_request_approvers.[N].name
    string    用户名
  result.approval_merge_request_approvers.[N].nick_name
    string    用户昵称
  result.approval_merge_request_approvers.[N].state
    string    用户状态
  result.approval_merge_request_approvers.[N].username
    string    用户iamId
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
  result.closed_at
    string    关闭时间
  result.created_at
    string    创建时间
  result.description
    string    合并请求描述
  result.devcloud_source_branch
    string    源分支
  result.id
    number    合并请求id
  result.iid
    number    当前仓库内合并请求序号
  result.is_source_branch_exist
    boolean    源分支是否存在
  result.merge_request_assignee_list.[N].id
    number    用户id
  result.merge_request_assignee_list.[N].name
    string    用户名
  result.merge_request_assignee_list.[N].state
    string    用户状态
  result.merge_request_assignee_list.[N].username
    string    用户iamId
  result.merge_request_diff.base_commit_sha
    string    base提交
  result.merge_request_diff.commits_count
    number    提交数
  result.merge_request_diff.created_at
    string    创建时间
  result.merge_request_diff.head_commit_sha
    string    head提交
  result.merge_request_diff.merge_request_id
    number    合并请求id
  result.merge_request_diff.start_commit_sha
    string    start提交
  result.merge_request_diff.updated_at
    string    更新时间
  result.merge_status
    string    是否可以被合并
  result.source_branch
    string    源分支
  result.state
    string    合并请求状态
  result.target_branch
    string    目标分支
  result.title
    string    标题
  result.updated_at
    string    更新时间
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "approval_merge_request_approvers": [
      {
        "id": 7513,
        "name": "emily",
        "nick_name": "emily",
        "state": "optional",
        "username": "0c1de3e61c80d56b1f7dc01164788784"
      },
      {
        "id": 7745,
        "name": "lmptest02",
        "nick_name": "lmptest02",
        "state": "optional",
        "username": "2ef8c2c835424e988ff33a8339ee1cb4"
      }
    ],
    "author": {
      "id": 6879,
      "name": "repo",
      "state": "active",
      "username": "e0c068bf68c44bfab87b763ff85da277"
    },
    "closed_at": "2021-12-08T16:34:50.000+08:00",
    "created_at": "2021-12-08T16:34:49.000+08:00",
    "description": "merge \"branch123\" into \"master\"\n新建文件 dsadsad11",
    "devcloud_source_branch": "branch123",
    "id": 6670,
    "iid": 1,
    "is_source_branch_exist": true,
    "merge_request_assignee_list": [
      {
        "id": 6743,
        "name": "六月飞雪",
        "state": "active",
        "username": "a618e34bd5704be3ae3395dfede06041"
      },
      {
        "id": 6747,
        "name": "管理员总账户",
        "state": "active",
        "username": "42dd0277cfb048dea856e4ee352e937d"
      }
    ],
    "merge_request_diff": {
      "base_commit_sha": "6e90282f6334433a9fe3be809a7c1eed1afbf10b",
      "commits_count": 2,
      "created_at": "2021-12-09T11:20:58.000+08:00",
      "head_commit_sha": "715fc146292edc31a588fbc74349a2b8d18dbc27",
      "merge_request_id": 6670,
      "start_commit_sha": "02f0482056d3b949699eb69683914466c84529af",
      "updated_at": "2021-12-09T11:20:58.000+08:00"
    },
    "merge_status": "unchecked",
    "source_branch": "branch123",
    "state": "opened",
    "target_branch": "master",
    "title": "tesafrds.",
    "updated_at": "2021-12-09T11:21:02.000+08:00"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
