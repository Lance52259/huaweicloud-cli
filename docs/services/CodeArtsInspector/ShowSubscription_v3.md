# ShowSubscription

资源版本查询接口

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/{{service}}/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service
    required    string    path    service
```

## 请求示例

```bash
hcloud CodeArtsInspector ShowSubscription/v3 --cli-profile=profileName --project_id=value --service=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  forcePurchase
    boolean    forcePurchase
  amount
    integer    amount
  expireTime
    string    expire_time
  limit
    integer    limit
  resources.[N].resourceId
    string    resourceId
  resources.[N].resourceSpecCode
    string    resourceSpecCode
  resources.[N].resourceType
    string    resourceType
  resources.[N].resourceSize
    integer    resourceSize
  resources.[N].expireTime
    string    expireTime
  resources.[N].status
    integer    status
  used
    integer    used
  type
    integer    type
  isNewUser
    boolean    isNewUser
  version
    string    version
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "amount": 6,
  "expire_time": "2024-07-31T15:59:59Z",
  "force_purchase": false,
  "is_new_user": false,
  "limit": 6,
  "resources": [
    {
      "expire_time": "2024-07-31T15:59:59Z",
      "resource_id": "ceb9ed25833c46a5ace8e6cad7bdb94e",
      "resource_size": 0,
      "resource_spec_code": "vss.enterprise",
      "resource_type": "hws.resource.type.vss",
      "status": 0
    }
  ],
  "type": 3,
  "used": 4,
  "version": "webscan.enterprise"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
