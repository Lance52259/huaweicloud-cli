# ListCommitStatistics

获取仓库上一次的提交统计信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    string    path    仓库的主键id
  --branch_name
    required    string    query    分支名
```

## 请求示例

```bash
hcloud CodeArtsRepo ListCommitStatistics/v3 --cli-profile=profileName --repository_id=value --branch_name=value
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
  result.all_branch_commits_count
    integer    仓库总提交次数
  result.codelines.[N].additions
    integer    每日增加代码行
  result.codelines.[N].date
    string    日期
  result.codelines.[N].deletions
    integer    每日删除代码行
  result.count
    integer    对应分支仓库总提交次数
  result.event.branch
    string    分支名
  result.event.created_at
    string    仓库统计创建的时间
  result.event.date
    string    仓库统计的日期
  result.event.id
    integer    仓库统计事件的id
  result.event.project_id
    integer    仓库id
  result.event.status
    string    仓库统计的状态: 等待统计waiting  正在统计active  完成统计finish
  result.event.updated_at
    string    仓库统计更新的时间
  result.event.user_id
    integer    用户id
  result.statistics.[N].add_lines
    integer    添加代码行
  result.statistics.[N].branch
    string    分支名
  result.statistics.[N].commit_count
    integer    提交次数
  result.statistics.[N].created_at
    string    仓库统计创建的时间
  result.statistics.[N].delete_lines
    integer    删除代码行
  result.statistics.[N].id
    integer    仓库统计记录id
  result.statistics.[N].project_id
    integer    仓库id
  result.statistics.[N].updated_at
    string    仓库统计更新的时间
  result.statistics.[N].user_name
    string    用户名
  result.total
    integer    仓库统计次数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "all_branch_commits_count": 1,
    "codelines": {
      "additions": 0,
      "date": "20191015",
      "deletions": 0
    },
    "count": 1,
    "event": null,
    "statistics": [],
    "total": 0
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
