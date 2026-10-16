# ListMergeRequest

获取仓库合并请求列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/repositories/{{repository_id}}/merge_request`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库短id
  --page
    optional    string    query    分页页数
  --per_page
    optional    string    query    每页数据数
  --search
    optional    string    query    匹配条件
  --state
    optional    string    query    匹配条件
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListMergeRequest/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequest/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "page": "value",
    "per_page": "value",
    "search": "value",
    "state": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequest/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.closed
    number    已关闭合并请求数
  result.merge_requests.[N].author.id
    number    用户id
  result.merge_requests.[N].author.name
    string    用户名
  result.merge_requests.[N].author.state
    string    用户状态
  result.merge_requests.[N].author.username
    string    用户iamId
  result.merge_requests.[N].author.name_cn
    string    用户别名
  result.merge_requests.[N].author.avatar_url
    string    头像url
  result.merge_requests.[N].author.email
    string    邮箱
  result.merge_requests.[N].closed_at
    string    关闭时间
  result.merge_requests.[N].created_at
    string    创建时间
  result.merge_requests.[N].description
    string    合并请求描述
  result.merge_requests.[N].devcloud_source_branch
    string    源分支
  result.merge_requests.[N].id
    number    合并请求id
  result.merge_requests.[N].iid
    number    当前仓库内合并请求序号
  result.merge_requests.[N].merge_request_assignee_list.[N].id
    number    用户id
  result.merge_requests.[N].merge_request_assignee_list.[N].name
    string    用户名
  result.merge_requests.[N].merge_request_assignee_list.[N].state
    string    用户状态
  result.merge_requests.[N].merge_request_assignee_list.[N].username
    string    用户iamId
  result.merge_requests.[N].merge_request_assignee_list.[N].name_cn
    string    用户别名
  result.merge_requests.[N].merge_request_assignee_list.[N].avatar_url
    string    头像url
  result.merge_requests.[N].merge_request_assignee_list.[N].email
    string    邮箱
  result.merge_requests.[N].merge_status
    string    是否可以被合并
  result.merge_requests.[N].source_branch
    string    源分支
  result.merge_requests.[N].state
    string    合并请求状态
  result.merge_requests.[N].target_branch
    string    目标分支
  result.merge_requests.[N].title
    string    标题
  result.merge_requests.[N].updated_at
    string    更新时间
  result.merged
    number    已合并合并请求数数
  result.opened
    number    开启中合并请求数
  result.total
    number    合并请求总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "closed": 0,
    "merge_requests": [
      {
        "author": {
          "id": 1234,
          "name": "repo",
          "state": "active",
          "username": "e0c068bf68c44bfab87b763ff85da277"
        },
        "closed_at": "2021-12-08T16:34:50.000+08:00",
        "created_at": "2021-12-08T16:34:49.000+08:00",
        "description": "merge \"branch123\" into \"master\"\n新建文件 dsadsad11",
        "devcloud_source_branch": "branch123",
        "id": 6670,
        "iid": 1,
        "merge_request_assignee_list": [
          {
            "id": 3333,
            "name": "示例账号",
            "state": "active",
            "username": "a618e34bd5704be3ae3395dfede06041"
          },
          {
            "id": 6747,
            "name": "示例账号",
            "state": "active",
            "username": "42dd0277cfb048dea856e4ee352e937d"
          }
        ],
        "merge_status": "can_be_merged",
        "source_branch": "branch123",
        "state": "opened",
        "target_branch": "master",
        "title": "tesafrds.",
        "updated_at": "2021-12-08T16:39:24.000+08:00"
      }
    ],
    "merged": 0,
    "opened": 1,
    "total": 1
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
