# ShowStatisticCommitV3

获取指定日期内代码仓指定分支的代码提交行数

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v3/repositories/{{repository_id}}/commit-lines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库短id
  --begin_date
    required    string    query    起始提交日期,格式为yyyy-MM-dd
  --end_date
    required    string    query    终止提交日期,格式为yyyy-MM-dd（begin_date和end_date时间间隔不超过60天）
  --ref_name
    required    string    query    分支名称
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "begin_date": "value",
    "end_date": "value",
    "ref_name": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ShowStatisticCommitV3/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.additions
    integer    增加的行数
  result.deletions
    integer    删除的行数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "additions": 9,
    "deletions": 6
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
