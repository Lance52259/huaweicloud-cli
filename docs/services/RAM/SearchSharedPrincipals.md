# SearchSharedPrincipals

检索共享资源的使用者或者共享给您的资源所有者。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/shared-principals/search`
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
  --principals.[N]
    optional    array<string>    body    指定资源使用者。
  --resource_share_ids.[N]
    optional    array<string>    body    指定资源共享实例的ID列表。
  --resource_urn
    optional    string    body    指定资源的URN。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM SearchSharedPrincipals --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchSharedPrincipals --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "principals": [
      {}
    ],
    "resource_owner": "self",
    "resource_share_ids": [
      {}
    ],
    "resource_urn": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM SearchSharedPrincipals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  shared_principals.[N].resource_share_id
    string    资源使用者绑定的资源共享实例的ID。
  shared_principals.[N].id
    string    资源使用者的账号ID或URN。
  shared_principals.[N].created_at
    string    资源使用者与资源共享实例关联的时间。
  shared_principals.[N].updated_at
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
  "shared_principals": [
    {
      "created_at": "2022-09-19T02:33:13.496Z",
      "id": "string",
      "resource_share_id": "string",
      "updated_at": "2022-09-19T02:33:13.496Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
