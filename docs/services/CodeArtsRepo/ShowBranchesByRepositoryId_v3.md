# ShowBranchesByRepositoryId

根据仓库id获取指定仓库的分支列表.

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_id}}/branches`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    string    path    仓库的主键id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowBranchesByRepositoryId/v3 --cli-profile=profileName --repository_id=value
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
  result.branches.[N].is_protected
    boolean    是否开启保护分支功能
  result.branches.[N].name
    string    分支名
  result.total
    integer    指定仓库的分支总数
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
        "is_protected": false,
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
