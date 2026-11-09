# SearchResourceShares

检索您创建的或者共享给您的资源共享实例详情。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/search`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RAM SearchResourceShares --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchResourceShares --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "name": "string",
    "permission_id": "string",
    "resource_owner": "self",
    "resource_share_ids": [
      {}
    ],
    "resource_share_status": "string",
    "tag_filters": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM SearchResourceShares --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_shares.[N].id
    string    资源共享实例的ID。
  resource_shares.[N].name
    string    资源共享实例的名称。
  resource_shares.[N].description
    string    资源共享实例的描述。
  resource_shares.[N].allow_external_principals
    boolean    资源共享实例是否支持共享给组织外账号。
  resource_shares.[N].owning_account_id
    string    资源共享实例的所有者ID。
  resource_shares.[N].status
    string    资源共享实例的状态。
  resource_shares.[N].tags.[N].key
    string    标签"键"的标识符或名称。
  resource_shares.[N].tags.[N].value
    string    标签"键"对应的"值"。您可以将标签的值设置为空字符串，但不能设置为null。
  resource_shares.[N].created_at
    string    创建资源共享实例的时间。
  resource_shares.[N].updated_at
    string    最后一次更新资源共享实例的时间。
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
