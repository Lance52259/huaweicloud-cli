# RejectResourceShareInvitation

拒绝来自其他账号的资源共享邀请。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-share-invitations/{{resource_share_invitation_id}}/reject`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_invitation_id
    required    string    path    资源共享邀请的ID。
```

## 请求示例

```bash
hcloud RAM RejectResourceShareInvitation --cli-profile=profileName --resource_share_invitation_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_share_invitation.receiver_account_id
    string    接收资源共享邀请的账号ID。
  resource_share_invitation.resource_share_id
    string    资源共享实例的ID。
  resource_share_invitation.resource_share_name
    string    资源共享实例的名称。
  resource_share_invitation.resource_share_invitation_id
    string    资源共享邀请的ID。
  resource_share_invitation.sender_account_id
    string    发送资源共享邀请的账号ID。
  resource_share_invitation.status
    string    资源共享邀请的当前状态。
  resource_share_invitation.created_at
    string    创建邀请的时间。
  resource_share_invitation.updated_at
    string    最后一次更新邀请的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_share_invitation": {
    "created_at": "2022-08-22T12:29:00.460Z",
    "receiver_account_id": "string",
    "resource_share_id": "string",
    "resource_share_invitation_id": "string",
    "resource_share_name": "string",
    "sender_account_id": "string",
    "status": "string",
    "updated_at": "2022-08-22T12:29:00.460Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
