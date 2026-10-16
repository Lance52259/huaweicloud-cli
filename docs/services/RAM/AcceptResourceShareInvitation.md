# AcceptResourceShareInvitation

接受来自其他账号的资源共享邀请。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-share-invitations/{{resource_share_invitation_id}}/accept`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_invitation_id
    required    string    path    资源共享邀请的ID。
```

## 请求示例

```bash
hcloud RAM AcceptResourceShareInvitation --cli-profile=profileName --resource_share_invitation_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_share_invitation": {
    "created_at": "2022-08-22T12:28:26.631Z",
    "receiver_account_id": "string",
    "resource_share_id": "string",
    "resource_share_invitation_id": "string",
    "resource_share_name": "string",
    "sender_account_id": "string",
    "status": "string",
    "updated_at": "2022-08-22T12:28:26.631Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
