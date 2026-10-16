# ApplySiteNetworkPolicy

应用分支网络策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies/{{policy_id}}/apply`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_policy
    string    -
  central_network_policy.id
    string    -
  central_network_policy.name
    string    -
  central_network_policy.description
    string    实例描述。不支持 <>。
  central_network_policy.version
    string    -
  central_network_policy.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_policy.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_policy.domain_id
    string    -
  central_network_policy.topology
    string    -
  central_network_policy_change_set
    string    -
  central_network_policy_change_set.operation_id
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
  "central_network_policy": {
    "created_at": "string",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "topology": "mesh",
    "updated_at": "string",
    "version": 1
  },
  "central_network_policy_change_set": [
    {
      "operation_id": "AddSiteNetworkSite"
    }
  ],
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
