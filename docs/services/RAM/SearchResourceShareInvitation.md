# SearchResourceShareInvitation

通过条件检索资源共享邀请。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-share-invitations/search`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RAM SearchResourceShareInvitation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchResourceShareInvitation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "marker": "value",
    "resource_share_ids": [
      {}
    ],
    "resource_share_invitation_ids": [
      {}
    ],
    "status": "value"
  }
}
```

```bash
hcloud RAM SearchResourceShareInvitation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
