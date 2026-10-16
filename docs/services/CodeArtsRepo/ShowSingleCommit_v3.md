# ShowSingleCommit

获取由commit id或分支或标记的名称标识的特定提交。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/{{repo_id}}/repository/commits/{{sha}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repo_id
    required    integer    path    仓库短id
  --sha
    required    string    path    commit id，仓库的branch名或tag名
  --stats
    optional    boolean    query    包括提交统计信息。默认值为true
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowSingleCommit/v3 --cli-profile=profileName --repo_id=1 --sha=value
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
  result.last_pipeline.id
    integer    流水线id
  result.last_pipeline.sha
    string    提交对应的SHA id
  result.last_pipeline.ref
    string    分支名
  result.last_pipeline.status
    string    流水线状态
  result.last_pipeline.web_url
    string    流水线url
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
    "last_pipeline": {
      "id": 292811,
      "ref": "master",
      "sha": "2202af08836f0afd762d1b151d15ac510b974bdf",
      "status": "running",
      "web_url": "https://repo.devcloud.cn-north-208.ulanqab.huawei.com/Pipeline_Beta_sdcs00001/202107171926/pipelines/292811"
    },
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
