# UpdateMergeRequestApprovalState

合并请求代码审核

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`PUT /v2/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/approval`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --merge_request_iid
    required    integer    path    合并请求的短id
  --repository_id
    required    string    path    仓库的主键id
  --action_type
    optional    string    body    操作类型,取值,通过:approve; 拒绝:reject; 撤销:reset
```

## 请求示例

```bash
hcloud CodeArtsRepo UpdateMergeRequestApprovalState/v3 --cli-profile=profileName --merge_request_iid=1 --repository_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.id
    integer    用户id
  result.name
    string    姓名
  result.username
    string    用户名
  result.name_cn
    string    操作类型
  result.email
    string    邮箱
  result.state
    string    状态
  result.updated_at
    string    更新时间
  result.avatar_url
    string    头像链接
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "avatar_url": "",
      "email": "",
      "id": "1",
      "name": "66666",
      "name_cn": "",
      "state": "approve",
      "updated_at": "2024-08-16T14:27:26.804+08:00",
      "user_name": "test"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
