# ListRelatedCommits

获取关联工作项信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_uuid}}/related-commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库长id
  --page
    optional    integer    query    页码
  --per_page
    optional    integer    query    每页数量
  --search
    optional    string    query    查询关键字
  --type
    optional    integer    query    关联工作项类型
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRelatedCommits/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRelatedCommits/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_uuid": "value"
  },
  "query": {
    "page": 1,
    "per_page": 1,
    "search": "value",
    "type": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListRelatedCommits/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total
    integer    -
  result.list.[N].id
    string    主键ID
  result.list.[N].iamId
    string    用户ID
  result.list.[N].userName
    string    用户名称
  result.list.[N].repositoryId
    string    仓库ID
  result.list.[N].type
    string    类型
  result.list.[N].userId
    string    用户ID
  result.list.[N].branchName
    string    分支名称
  result.list.[N].commitId
    string    Commit ID
  result.list.[N].commitShortId
    string    Commit 短ID
  result.list.[N].commitMsg
    string    提交信息
  result.list.[N].commitUrl
    string    提交URL
  result.list.[N].commitType
    string    提交类型
  result.list.[N].relatedId
    string    -
  result.list.[N].createAt
    string    创建时间
  result.list.[N].updateAt
    string    更新时间
  result.list.[N].relatedUrl
    string    -
  result.list.[N].message
    string    描述
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "branchName": "master",
      "commitId": "1",
      "commitMsg": "1",
      "commitShortId": "1",
      "commitType": "",
      "commitUrl": "",
      "createdAt": "",
      "iamId": "66666",
      "id": "1",
      "message": "",
      "relatedId": "",
      "relatedUrl": "",
      "repositoryId": "8",
      "type": "commit",
      "updatedAt": "",
      "userId": "6776",
      "userName": "test"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
