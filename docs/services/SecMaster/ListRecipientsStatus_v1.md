# ListRecipientsStatus

查询收件人状态

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/emails/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --email_address
    required    string    body    收件人邮箱,可以为多个，多个时由英文分号(";")分隔
```

## 请求示例

```bash
hcloud SecMaster ListRecipientsStatus/v1 --cli-profile=profileName --project_id=value --workspace_id=value --email_address=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].address
    string    邮箱地址
  [N].confirm_status
    string    邮箱状态，FINISH表示已通过校验；其他状态需要校验
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "address": "xx@xx.com",
    "confirm_status": "FINISH"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
