# CreateSiteNetworkPolicy

创建一份只读的分支网络的策略。如果您有策略文档内容改动，需要基于此版本重新创建一个新版本的策略。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --site_network_id
    required    string    path    分支网络的ID。
  --site_network_policy
    required    object    body    -
  --site_network_policy.created_at
    required    string    body    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  --site_network_policy.domain_id
    required    string    body    实例所属账号ID。
  --site_network_policy.id
    required    string    body    实例ID。
  --site_network_policy.name
    required    string    body    实例名称。
  --site_network_policy.topology
    required    string    body    拓扑结构。
    - p2p（点对点拓扑）
    - mesh （网状拓扑）
    - star （星形拓扑）
    - hybrid （混合拓扑）
  --site_network_policy.updated_at
    required    string    body    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  --site_network_policy.version
    required    integer    body    版本标识符
  --site_network_policy.description
    optional    string    body    实例描述。不支持 <>。
```

## 请求示例

1. 执行 `hcloud CC CreateSiteNetworkPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateSiteNetworkPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "site_network_policy": {
      "created_at": "value",
      "description": "value",
      "domain_id": "value",
      "id": "value",
      "name": "value",
      "topology": "value",
      "updated_at": "value",
      "version": 1
    }
  },
  "path": {
    "domain_id": "value",
    "site_network_id": "value"
  }
}
```

```bash
hcloud CC CreateSiteNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  site_network_policy
    string    -
  site_network_policy.id
    string    -
  site_network_policy.name
    string    -
  site_network_policy.description
    string    实例描述。不支持 <>。
  site_network_policy.version
    string    -
  site_network_policy.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_network_policy.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  site_network_policy.domain_id
    string    -
  site_network_policy.topology
    string    -
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_network_policy": {
    "created_at": "string",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "topology": "mesh",
    "updated_at": "string",
    "version": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
