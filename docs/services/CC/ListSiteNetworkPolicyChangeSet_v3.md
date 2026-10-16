# ListSiteNetworkPolicyChangeSet

查询与当前应用分支网络策略的变化集。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies/{{policy_id}}/change-set`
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
hcloud CC ListSiteNetworkPolicyChangeSet/v3 --cli-profile=profileName --domain_id=value --policy_id=value --site_network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info
    string    -
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  site_network_policy_change_set
    string    -
  site_network_policy_change_set.operation_id
    string    操作类型。
    - AddSiteNetworkSite: 新增分支网络站点
    - RemoveSiteNetworkSite: 删除分支网络站点
    - AddSiteConnection: 新增分支网络连接
    - RemoveSiteConnection: 删除分支网络连接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_network_policy_change_set": [
    {
      "operation_id": "AddSiteNetworkSite"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
