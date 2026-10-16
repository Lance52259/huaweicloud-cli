# CreateCommit

能够一次提交位于不同目录的多个文件，目录不存在时，能自动创建目录。支持强制覆盖选项，当选择强制覆盖标志为true时，忽略冲突，强制提交。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/projects/{{repo_id}}/repository/commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repo_id
    required    integer    path    仓库短id
  --actions.[N].action
    required    string    body    要执行的操作：create、delete、move、update、chmod
  --actions.[N].file_path
    required    string    body    文件的完整路径。例如lib/class.rb
  --branch
    required    string    body    目标分支
  --commit_message
    required    string    body    提交信息
  --actions.[N].content
    optional    string    body    文件内容，create和update操作时必须。未指定内容的移动操作将保留现有文件内容，内容的任何其他值将覆盖文件内容。
  --actions.[N].encoding
    optional    string    body    文件编码：text、base64。默认为text
  --actions.[N].execute_filemode
    optional    boolean    body    启用或者禁用文件的执行模式。仅在chmod操作时生效
  --actions.[N].last_commit_id
    optional    string    body    最后一个已知的提交ID。仅在update、move、delete操作时生效
  --actions.[N].previous_path
    optional    string    body    要移动的文件的原始完整路径。例如lib/class1.rb。仅在move操作时生效
  --author_email
    optional    string    body    提交作者的电子邮件地址
  --author_name
    optional    string    body    提交作者的名称
  --force
    optional    boolean    body    是否覆盖目标分支。当true时，使用基于start_branch的新提交覆盖目标分支
  --start_branch
    optional    string    body    创建分支时，新的分支名
  --stats
    optional    boolean    body    是否包括提交统计信息。默认值为true
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateCommit/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateCommit/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {
        "action": "value",
        "content": "value",
        "encoding": "value",
        "execute_filemode": true,
        "file_path": "value",
        "last_commit_id": "value",
        "previous_path": "value"
      }
    ],
    "author_email": "value",
    "author_name": "value",
    "branch": "value",
    "commit_message": "value",
    "force": true,
    "start_branch": "value",
    "stats": true
  },
  "path": {
    "repo_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateCommit/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    提交对应的SHA id
  result.short_id
    string    提交对应的短SHA id
  result.title
    string    提交标题
  result.author_name
    string    作者
  result.author_email
    string    作者邮箱
  result.committer_name
    string    提交作者
  result.committer_email
    string    提交作者邮箱
  result.created_at
    string    创建时间
  result.message
    string    提交信息
  result.parent_ids.[N]
    array<string>    父提交id
  result.committed_date
    string    提交时间
  result.authored_date
    string    作者提交时间
  result.stats.additions
    integer    变更增加的行数
  result.stats.deletions
    integer    变更删除的行数
  result.stats.total
    integer    变更的总行数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "author_email": null,
    "author_name": "repo",
    "authored_date": null,
    "committed_date": "2021-09-26T03:44:51.000Z",
    "committer_email": null,
    "committer_name": "repo",
    "created_at": "2021-09-26T03:44:51.000Z",
    "id": "85a0a9d5c6e43bc9c3e443ac01f789e24eeef02b",
    "message": "some commit message",
    "parent_ids": [
      "5c114bb316dff4d4a046e09a5c44c816f2433140"
    ],
    "short_id": "85a0a9d5",
    "stats": {
      "additions": 1,
      "deletions": 0,
      "total": 1
    },
    "title": "some commit message"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
