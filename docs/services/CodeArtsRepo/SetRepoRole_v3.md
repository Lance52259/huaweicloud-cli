# SetRepoRole

给仓库中成员设置仓库的操作权限，

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`PUT /v1/repositories/{{repository_uuid}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --member_id
    required    string    path    用户id
  --repository_uuid
    required    string    path    仓库uuid(由CreateRepository接口返回)
  --role
    required    integer    body    设置仓库的成员权限，取值范围：20 -> 只读成员 30->普通成员，40->管理员
```

## 请求示例

```bash
hcloud CodeArtsRepo SetRepoRole/v3 --cli-profile=profileName --member_id=value --repository_uuid=value --role=1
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
