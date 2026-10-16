# ListCommits

根据仓库短ID获取提交信息，支持根据文件路径，查询这个路径下所有的commits列表。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/{{repo_id}}/repository/commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repo_id
    required    integer    path    仓库短id
  --all
    optional    boolean    query    是否检索仓库中每个提交
  --page
    optional    integer    query    页码
  --path
    optional    string    query    文件路径
  --per_page
    optional    integer    query    每页条目数
  --ref_name
    optional    string    query    仓库的branch名或tag名，如果为空则查询默认分支
  --since
    optional    string    query    在此日期之后或当天提交，格式 YYYY-MM-DDTHH:MM:SSZ
  --until
    optional    string    query    在此日期之前或当天提交，格式 YYYY-MM-DDTHH:MM:SSZ
  --with_stats
    optional    boolean    query    有关每个提交的统计信息是否添加到响应中
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListCommits/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommits/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repo_id": 1
  },
  "query": {
    "all": true,
    "page": 1,
    "path": "value",
    "per_page": 1,
    "ref_name": "value",
    "since": "value",
    "until": "value",
    "with_stats": true
  }
}
```

```bash
hcloud CodeArtsRepo ListCommits/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.[N].id
    string    提交对应的SHA id
  result.[N].short_id
    string    提交对应的短SHA id
  result.[N].title
    string    提交标题
  result.[N].author_name
    string    作者
  result.[N].author_email
    string    作者邮箱
  result.[N].committer_name
    string    提交作者
  result.[N].committer_email
    string    提交作者邮箱
  result.[N].created_at
    string    创建时间
  result.[N].message
    string    提交信息
  result.[N].parent_ids.[N]
    array<string>    父提交id
  result.[N].committed_date
    string    提交时间
  result.[N].authored_date
    string    作者提交时间
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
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
      "title": "some commit message"
    },
    {
      "author_email": null,
      "author_name": "repo",
      "authored_date": null,
      "committed_date": "2021-08-26T12:02:58.000Z",
      "committer_email": null,
      "committer_name": "repo",
      "created_at": "2021-08-26T12:02:58.000Z",
      "id": "5c114bb316dff4d4a046e09a5c44c816f2433140",
      "message": "更新README.md",
      "parent_ids": [
        "646fc72bd87eb02e1e84bf3b82179c7f6d22c2c2"
      ],
      "short_id": "5c114bb3",
      "title": "更新README.md"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
