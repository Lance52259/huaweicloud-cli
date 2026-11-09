# SearchResourceShareAssociations

检索您拥有的资源共享实例中绑定的共享资源和资源使用者。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-share-associations/search`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --association_type
    required    string    body    指定绑定的类型（principal或resource）。
  --association_status
    optional    string    body    指定绑定的状态。
  --limit
    optional    integer    body    分页页面的最大值。
  --marker
    optional    string    body    页面标记。
  --principal
    optional    string    body    指定绑定的资源使用者。
  --resource_ids.[N]
    optional    array<string>    body    指定共享资源ID列表。
  --resource_share_ids.[N]
    optional    array<string>    body    指定资源共享实例的ID列表。
  --resource_urn
    optional    string    body    指定绑定的共享资源URN。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM SearchResourceShareAssociations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM SearchResourceShareAssociations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "association_status": "string",
    "association_type": "principal",
    "limit": 0,
    "marker": "string",
    "principal": "string",
    "resource_ids": [
      {}
    ],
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
hcloud RAM SearchResourceShareAssociations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_share_associations.[N].associated_entity
    string    绑定的实体。这可以是共享资源的URN、账号ID、组织根的URN或OU的URN之一。
  resource_share_associations.[N].association_type
    string    绑定中包含的实体类型。
  resource_share_associations.[N].created_at
    string    绑定被创建的时间。
  resource_share_associations.[N].updated_at
    string    最后一次更新绑定的时间。
  resource_share_associations.[N].external
    boolean    标识资源使用者是否和共享的拥有者属于同一个组织
  resource_share_associations.[N].resource_share_id
    string    资源共享实例的ID。
  resource_share_associations.[N].resource_share_name
    string    资源共享实例的名称。
  resource_share_associations.[N].status
    string    绑定的当前状态。
  resource_share_associations.[N].status_message
    string    绑定的当前状态的描述。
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
  "resource_share_associations": [
    {
      "associated_entity": "string",
      "association_type": "string",
      "created_at": "2022-09-19T02:10:16.960Z",
      "external": true,
      "resource_share_id": "string",
      "resource_share_name": "string",
      "status": "string",
      "status_message": "string",
      "updated_at": "2022-09-19T02:10:16.960Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
