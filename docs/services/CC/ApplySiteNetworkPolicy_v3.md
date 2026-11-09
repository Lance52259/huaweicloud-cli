# ApplySiteNetworkPolicy

应用分支网络策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies/{{policy_id}}/apply`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --policy_id
    required    string    path    网络策略ID。
  --site_network_id
    required    string    path    分支网络的ID。
```

## 请求示例

```bash
hcloud CC ApplySiteNetworkPolicy/v3 --cli-profile=profileName --domain_id=value --policy_id=value --site_network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_policy.id
    string    实例ID。
  central_network_policy.name
    string    实例名称。
  central_network_policy.description
    string    实例描述。不支持 <>。
  central_network_policy.version
    integer    版本标识符
  central_network_policy.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_policy.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_policy.domain_id
    string    实例所属账号ID。
  central_network_policy.topology
    string    拓扑结构。
    - p2p（点对点拓扑）
    - mesh （网状拓扑）
    - star （星形拓扑）
    - hybrid （混合拓扑）
  central_network_policy_change_set.[N].operation_id
    string    操作类型。
    - AddSiteNetworkSite: 新增分支网络站点
    - RemoveSiteNetworkSite: 删除分支网络站点
    - AddSiteConnection: 新增分支网络连接
    - RemoveSiteConnection: 删除分支网络连接
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_policy": {},
  "central_network_policy_change_set": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
