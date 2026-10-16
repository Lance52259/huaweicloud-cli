# SearchResourceShares

检索您创建的或者共享给您的资源共享实例详情。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/search`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_owner
    required    string    body    检索您创建的或共享给您的（self或者other-accounts）资源共享实例。
  --limit
    optional    integer    body    分页页面的最大值。
  --marker
    optional    string    body    页面标记。
  --name
    optional    string    body    资源共享实例名称。
  --permission_id
    optional    string    body    权限ID。
  --resource_share_ids.[N]
    optional    array<string>    body    资源共享实例的ID列表。
  --resource_share_status
    optional    string    body    资源共享实例的状态。
  --tag_filters.[N].key
    optional    string    body    标签"键"的标识符或名称。
  --tag_filters.[N].values.[N]
    optional    array<string>    body    标签"键"对应的"值"列表。
```

## 请求示例

1. 执行 `hcloud RAM SearchResourceShares --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchResourceShares --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "permission_id": "value",
    "resource_owner": "value",
    "resource_share_ids": [
      {}
    ],
    "resource_share_status": "value",
    "tag_filters": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  }
}
```

```bash
hcloud RAM SearchResourceShares --cli-profile=profileName --cli-jsonInput=request.json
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
  "resource_shares": [
    {
      "allow_external_principals": true,
      "created_at": "2023-01-06T08:24:55.638Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "owning_account_id": "string",
      "status": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "2023-01-06T08:24:55.638Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
