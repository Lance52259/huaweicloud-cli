# ShowRepositoryStatistics

根据仓库短id，查询仓库的代码提交记录统计

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`POST /v1/repositories/{{repository_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    仓库的主键id
  --branch_name
    required    string    body    仓库分支名
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryStatistics/v3 --cli-profile=profileName --repository_id=1 --branch_name=value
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
  result.can_statistics
    boolean    仓库是否可以统计
  result.join_id
    string    sidekiq任务的 id
  result.message
    string    启动仓库统计返回的信息
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "can_statistics": false,
    "join_id": "2a48a9fd140dd4efabcc6e07",
    "message": "operation success"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
