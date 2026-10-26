# DeleteRepoMember

删除仓库成员

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`DELETE /v1/repositories/{{repository_uuid}}/members/{{member_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --member_id
    required    string    path    仓库成员id
  --repository_uuid
    required    string    path    仓库uuid(由CreateRepository接口返回)
```

## 请求示例

```bash
hcloud CodeArtsRepo DeleteRepoMember/v3 --cli-profile=profileName --member_id=value --repository_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result
    object    -
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {},
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
