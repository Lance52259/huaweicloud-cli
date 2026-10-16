# ListBranchesByRepositoryId

获取仓库分支列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/branches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库短id
  --match
    optional    string    query    匹配条件
  --page
    optional    string    query    分页页数
  --per_page
    optional    string    query    每页数据数
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "match": "value",
    "page": "value",
    "per_page": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListBranchesByRepositoryId/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.branches.[N].commit.committed_date
    string    提交时间
  result.branches.[N].commit.committer_name
    string    提交者
  result.branches.[N].commit.id
    string    提交id
  result.branches.[N].commit.message
    string    提交信息
  result.branches.[N].commit.short_id
    string    提交短id
  result.branches.[N].commit.title
    string    提交标题
  result.branches.[N].diverging_commit_counts.ahead
    number    领先提交数
  result.branches.[N].diverging_commit_counts.behind
    number    滞后提交数
  result.branches.[N].name
    string    分支名
  result.total
    number    总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "branches": [
      {
        "commit": {
          "committed_date": "2021-12-06T09:24:50.000+08:00",
          "committer_name": "repo",
          "id": "2912b8f2328e798f7d544272ffaebfccccb598ab",
          "message": "Initial commit",
          "short_id": "2912b8f2",
          "title": "Initial commit"
        },
        "diverging_commit_counts": {
          "ahead": 0,
          "behind": 0
        },
        "name": "master"
      }
    ],
    "total": 1
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
