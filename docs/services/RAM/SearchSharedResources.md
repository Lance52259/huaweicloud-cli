# SearchSharedResources

检索您共享的或共享给您的资源。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/shared-resources/search`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_owner
    required    string    body    指定资源共享实例的所有者（self或者other-accounts）。
  --limit
    optional    integer    body    分页页面的最大值。
  --marker
    optional    string    body    页面标记。
  --principal
    optional    string    body    指定资源使用者。
  --resource_ids.[N]
    optional    array<string>    body    指定资源ID列表。
  --resource_region
    optional    string    body    资源所在的区域。
  --resource_share_ids.[N]
    optional    array<string>    body    指定资源共享实例的ID列表。
  --resource_type
    optional    string    body    指定资源类型。
  --resource_urns.[N]
    optional    array<string>    body    指定资源URN的列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM SearchSharedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchSharedResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "principal": "string",
    "resource_ids": [
      {}
    ],
    "resource_owner": "self",
    "resource_region": "string",
    "resource_share_ids": [
      {}
    ],
    "resource_type": "string",
    "resource_urns": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM SearchSharedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  shared_resources.[N].resource_urn
    string    资源的统一资源名称。
  shared_resources.[N].created_at
    string    资源与资源共享实例关联的时间。
  shared_resources.[N].updated_at
    string    最后一次更新资源共享实例的时间。
  shared_resources.[N].resource_type
    string    资源的类型。
  shared_resources.[N].resource_share_id
    string    资源绑定的资源共享实例的ID。
  shared_resources.[N].status
    string    资源绑定的当前状态。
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
  "shared_resources": [
    {
      "created_at": "2022-09-19T02:32:23.735Z",
      "resource_share_id": "string",
      "resource_type": "string",
      "resource_urn": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:32:23.735Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
