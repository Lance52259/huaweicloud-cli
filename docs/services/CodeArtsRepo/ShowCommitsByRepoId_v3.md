# ShowCommitsByRepoId

根据仓库id查询仓库某分支对应的提交.

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_id}}/commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库主键id
  --ref_name
    required    string    query    分支或标签名，支持SHA格式
  --author
    optional    string    query    提交作者
  --begin_date
    optional    string    query    起始提交日期，格式为yyyy-MM-dd
  --end_date
    optional    string    query    终止提交日期，格式为yyyy-MM-dd
  --message
    optional    string    query    提交信息
  --page_index
    optional    integer    query    分页索引
  --page_size
    optional    integer    query    每页数据量
  --path
    optional    string    query    文件路径
  --stat_format
    optional    string    query    提交的文件变更详情信息（不包含diff）
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author": "value",
    "begin_date": "value",
    "end_date": "value",
    "message": "value",
    "page_index": 1,
    "page_size": 1,
    "path": "value",
    "ref_name": "value",
    "stat_format": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ShowCommitsByRepoId/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.commits.[N].author_email
    string    作者邮箱
  result.commits.[N].author_name
    string    作者
  result.commits.[N].authored_date
    string    作者提交时间
  result.commits.[N].committed_date
    string    提交时间
  result.commits.[N].committer_email
    string    提交作者邮箱
  result.commits.[N].committer_name
    string    提交作者
  result.commits.[N].format
    object    文件变更的详情信息，其格式由请求查询参数 stat_format 决定
  result.commits.[N].id
    string    提交对应的SHA id
  result.commits.[N].message
    string    提交的信息
  result.commits.[N].parent_ids.[N]
    array<string>    父提交id
  result.total
    integer    提交总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "commits": [
      {
        "author_email": "repo@huawei.com",
        "author_name": "repo",
        "authored_date": null,
        "committed_date": "2019-10-15 09:40:29",
        "committer_email": "repo@huawei.com",
        "committer_name": "repo",
        "id": "a27fafa7d8da2dd55f691bef989226d22f50d8ce",
        "message": "Initial commit",
        "parent_ids": []
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
