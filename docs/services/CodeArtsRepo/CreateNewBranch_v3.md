# CreateNewBranch

根据仓库id在指定仓库中创建分支

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v2/repositories/{{repository_id}}/branches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    string    path    仓库的主键id
  --branch_name
    required    string    body    分支名称
  --ref
    required    string    body    源分支名称
```

## 请求示例

```bash
hcloud CodeArtsRepo CreateNewBranch/v3 --cli-profile=profileName --repository_id=value --branch_name=value --ref=value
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
  result.name
    string    分支名称
  result.commit.id
    string    提交对应的SHA id
  result.commit.short_id
    string    提交对应的短SHA id
  result.commit.created_at
    string    创建时间
  result.commit.title
    string    提交标题
  result.commit.parent_ids.[N]
    array<string>    父提交id
  result.commit.message
    string    提交信息
  result.commit.author_name
    string    作者
  result.commit.committer_name
    string    提交作者
  result.commit.committed_date
    string    提交时间
  result.protected
    boolean    是否保护
  result.developers_can_push
    boolean    是否允许开发者提交
  result.developers_can_merge
    boolean    是否允许开发者合并
  result.master_can_push
    boolean    是否允许管理员提交
  result.master_can_merge
    boolean    是否允许管理员合并
  result.no_one_can_push
    boolean    没有人允许提交
  result.no_one_can_merge
    boolean    没有人允许合并
  result.in_an_opened_merge_request
    boolean    是否在一个打开的合并请求
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "commit": {
      "author_name": "repo",
      "committed_date": "2022-03-08T03:14:39.000Z",
      "committer_name": "repo",
      "created_at": "2022-03-08T03:14:39.000Z",
      "id": "3b68902cf0eb7de3d5c8757e4a990bc3fe0af349",
      "message": "新建文件",
      "parent_ids": [
        "08618c900a4048aae7e4cd88913d3d521eae02eb"
      ],
      "short_id": "3b68902c",
      "title": "新建文件"
    },
    "developers_can_merge": false,
    "developers_can_push": false,
    "in_an_opened_merge_request": false,
    "master_can_merge": false,
    "master_can_push": false,
    "name": "master",
    "no_one_can_merge": true,
    "no_one_can_push": true,
    "protected": true
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
