# ListMergeRequestReviewers

根据仓库短ID和合并请求短ID获取检视人信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/approval-reviewers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    合并请求的短id
  --repository_id
    required    string    path    仓库的主键id
  --page
    optional    integer    query    页码
  --per_page
    optional    integer    query    每页条数
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequestReviewers/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestReviewers/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": "value"
  },
  "query": {
    "page": 1,
    "per_page": 1
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestReviewers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.approval_merge_request_reviewers.[N].id
    integer    id
  result.approval_merge_request_reviewers.[N].username
    string    用户名
  result.approval_merge_request_reviewers.[N].name
    string    名称
  result.approval_merge_request_reviewers.[N].nick_name
    string    昵称
  result.approval_merge_request_reviewers.[N].state
    string    检视状态
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "approval_merge_request_reviewers": [
      {
        "id": 453613,
        "name": "test",
        "nick_name": "test",
        "state": "required",
        "username": "test"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
