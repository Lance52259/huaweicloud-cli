# ListRepositoryCommits

获取仓库的提交历史列表。

如果仓库是公开的，接口可无认证调用。

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{namespace}}/{{project}}/repository/commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    仓库所属空间
  --project
    required    string    path    仓库名
  --ref_name
    required    string    query    分支或者标签名
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    页码数，默认为1。
    
    取值大于等于1。
```

## 请求示例

1. 执行 `hcloud OpenSource ListRepositoryCommits --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OpenSource ListRepositoryCommits --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace": "value",
    "project": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "ref_name": "value"
  }
}
```

```bash
hcloud OpenSource ListRepositoryCommits --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commits.[N].id
    string    commit id
  commits.[N].message
    string    提交信息
  commits.[N].short_id
    string    commit 短id
  commits.[N].title
    string    标题
  commits.[N].committer_name
    string    提交者名字
  commits.[N].committed_date
    string    提交日期
  total_count
    integer    仓库的分支总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commits": [
    {
      "committed_date": "2019-10-25T13:02:57.000Z",
      "committer_name": "BinaryFZ",
      "id": "cc841bd77f9970cc9de13e7df725555b1c44fae9",
      "message": "merge sync_from_gitee into master",
      "short_id": "cc841bd7",
      "title": "merge sync_from_gitee into master"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
