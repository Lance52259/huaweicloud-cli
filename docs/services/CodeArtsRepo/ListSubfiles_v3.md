# ListSubfiles

获取分支目录下的文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/sub-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --branch_name
    required    string    path    分支名称
  --repository_uuid
    required    string    path    仓库id
  --limit
    optional    integer    query    记录数量
  --offset
    optional    integer    query    偏移量
  --path
    optional    string    query    文件路径
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListSubfiles/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListSubfiles/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "branch_name": "value",
    "repository_uuid": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListSubfiles/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.trees.[N].blob_id
    string    存储块id
  result.trees.[N].commit.author_email
    string    作者邮箱
  result.trees.[N].commit.author_name
    string    作者
  result.trees.[N].commit.authored_date
    string    作者提交时间
  result.trees.[N].commit.committed_date
    string    提交时间
  result.trees.[N].commit.committer_email
    string    提交作者邮箱
  result.trees.[N].commit.committer_name
    string    提交作者
  result.trees.[N].commit.format
    object    文件变更的详情信息，其格式由请求查询参数 stat_format 决定
  result.trees.[N].commit.id
    string    提交对应的SHA id
  result.trees.[N].commit.message
    string    提交的信息
  result.trees.[N].commit.parent_ids.[N]
    array<string>    父提交id
  result.trees.[N].file_name
    string    文件名称
  result.trees.[N].file_path
    string    文件路径
  result.trees.[N].md5
    string    MD5
  result.trees.[N].type
    string    存储类型
  result.total
    integer    记录总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "total": 5,
    "trees": [
      {
        "blob_id": "ef69ef5dc0c53022fe52a4d02de15f73d96e055c",
        "commit": {
          "author_email": "repo@huawei.com",
          "author_name": "repo",
          "committed_date": "2019-11-13 11:29:26",
          "committer_email": "repo@huawei.com",
          "committer_name": "repo",
          "id": "1cfd6d81fff948828c7f59bda74c0ef80e53def0",
          "message": "init\n",
          "parent_ids": []
        },
        "file_name": "csharpDemo.png",
        "file_path": "images/csharpDemo.png",
        "md5": "8830d25fe6b4e2cd14d75ddb5cae73a7",
        "type": "blob"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
