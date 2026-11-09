# SearchResourceShareInvitation

通过条件检索资源共享邀请。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-share-invitations/search`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    body    分页页面的最大值。
  --marker
    optional    string    body    分页位置标识。从marker指定索引的下一条数据开始查询。查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据响应体中marker值配入此参数。
  --resource_share_ids.[N]
    optional    array<string>    body    资源共享实例的ID列表。
  --resource_share_invitation_ids.[N]
    optional    array<string>    body    资源共享邀请的ID列表。
  --status
    optional    string    body    资源共享邀请的当前状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM SearchResourceShareInvitation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchResourceShareInvitation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "resource_share_ids": [
      {}
    ],
    "resource_share_invitation_ids": [
      {}
    ],
    "status": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM SearchResourceShareInvitation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_share_invitations.[N].receiver_account_id
    string    接收资源共享邀请的账号ID。
  resource_share_invitations.[N].resource_share_id
    string    资源共享实例的ID。
  resource_share_invitations.[N].resource_share_name
    string    资源共享实例的名称。
  resource_share_invitations.[N].resource_share_invitation_id
    string    资源共享邀请的ID。
  resource_share_invitations.[N].sender_account_id
    string    发送资源共享邀请的账号ID。
  resource_share_invitations.[N].status
    string    资源共享邀请的当前状态。
  resource_share_invitations.[N].created_at
    string    创建邀请的时间。
  resource_share_invitations.[N].updated_at
    string    最后一次更新邀请的时间。
  page_info.previous_marker
    string    上一页的页面标识。
  page_info.next_marker
    string    下一页的页面标识。
  page_info.current_count
    integer    页面数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "resource_share_invitations": [
    {
      "created_at": "2022-09-23T06:43:43.999Z",
      "receiver_account_id": "string",
      "resource_share_id": "string",
      "resource_share_invitation_id": "string",
      "resource_share_name": "string",
      "sender_account_id": "string",
      "status": "string",
      "updated_at": "2022-09-23T06:43:43.999Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
