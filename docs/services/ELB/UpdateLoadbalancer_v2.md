# UpdateLoadbalancer

更新负载均衡器。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    待更新的负载均衡器id
  --loadbalancer.admin_state_up
    optional    boolean    body    负载均衡器的管理状态。只支持设定为true，该字段的值无实际意义。
  --loadbalancer.description
    optional    string    body    负载均衡器的描述信息
  --loadbalancer.name
    optional    string    body    负载均衡器名称。
  --loadbalancer.protection_reason
    optional    string    body    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
  --loadbalancer.protection_status
    optional    string    body    修改保护状态, 取值：
    - nonProtection: 不保护
    - consoleProtection: 控制台修改保护
```

## 请求示例

1. 执行 `hcloud ELB UpdateLoadbalancer/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB UpdateLoadbalancer/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "loadbalancer": {
      "admin_state_up": true,
      "description": "value",
      "name": "value",
      "protection_reason": "value",
      "protection_status": "value"
    }
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB UpdateLoadbalancer/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancer.id
    string    负载均衡器ID
  loadbalancer.tenant_id
    string    负载均衡器所在的项目ID。
  loadbalancer.name
    string    负载均衡器名称。
  loadbalancer.description
    string    负载均衡器的描述信息
  loadbalancer.vip_subnet_id
    string    负载均衡器所在的子网的IPv4子网ID。仅支持内网类型。
  loadbalancer.vip_port_id
    string    负载均衡器虚拟IP对应的端口ID
  loadbalancer.vip_address
    string    负载均衡器的虚拟IP。
  loadbalancer.listeners.[N].id
    string    资源ID
  loadbalancer.pools.[N].id
    string    资源ID
  loadbalancer.provider
    string    负载均衡器的供应者名称。只支持vlb
  loadbalancer.operating_status
    string    负载均衡器的操作状态
  loadbalancer.provisioning_status
    string    负载均衡器的配置状态
  loadbalancer.admin_state_up
    boolean    负载均衡器的管理状态。只支持设定为true，该字段的值无实际意义。
  loadbalancer.created_at
    string    负载均衡器的创建时间
  loadbalancer.updated_at
    string    负载均衡器的更新时间
  loadbalancer.enterprise_project_id
    string    负载均衡器的企业项目ID。
  loadbalancer.project_id
    string    负载均衡器所在的项目ID。
  loadbalancer.tags.[N]
    array<string>    标签值
  loadbalancer.publicips.[N].publicip_id
    string    弹性公网ip配置id
  loadbalancer.publicips.[N].publicip_address
    string    IP地址
  loadbalancer.publicips.[N].ip_version
    integer    IP版本信息。 取值范围：4和6 4：IPv4 6：IPv6
    
    [不支持IPv6，请勿设置为6。](tag:dt,dt_test)
  loadbalancer.charge_mode
    string    收费模式。取值：
    
    flavor：按规格计费
    lcu：按使用量计费
    说明：弹性扩缩容实例该字段无效，按lcu收费；包周期实例该字段无效，按预付费收费。
  loadbalancer.billing_info
    string    资源账单信息，取值：
        - 空：按需计费。
        - 非空：包周期计费，
    
    包周期计费billing_info字段的格式为：order_id:product_id:region_id:project_id。
  loadbalancer.frozen_scene
    string    负载均衡器的冻结场景。若负载均衡器有多个冻结场景，用逗号分隔。取值：
    
    POLICE：公安冻结场景。
    ILLEGAL：违规冻结场景。
    VERIFY：客户未实名认证冻结场景。
    PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
    AREAR：欠费冻结场景。
  loadbalancer.protection_status
    string    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  loadbalancer.protection_reason
    string    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "billing_info": null,
    "charge_mode": "flavor",
    "created_at": "2022-11-04T09:58:58",
    "description": "some description",
    "enterprise_project_id": "0",
    "frozen_scene": null,
    "id": "0517bb97-ce1b-4164-9d59-eef538bdc146",
    "listeners": [],
    "name": "myelb",
    "operating_status": "ONLINE",
    "pools": [],
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "97.97.2.171",
        "publicip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d"
      }
    ],
    "tags": [],
    "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
    "updated_at": "2022-11-07T02:14:39",
    "vip_address": "192.168.0.87",
    "vip_port_id": "56ac3450-7622-4385-bc72-67a96d2a5ff0",
    "vip_subnet_id": "79385dd9-c65e-4d4a-b030-ae73ed2faec2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
