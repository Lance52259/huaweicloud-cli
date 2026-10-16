# ListLoadbalancers

查询负载均衡器列表。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/loadbalancers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    负载均衡器的管理状态。负载均衡器停用时不再接收流量。取值范围：true：启用负载均衡器；false：停用负载均衡器。
  --description
    optional    string    query    负载均衡器的描述信息。
  --enterprise_project_id
    optional    string    query    企业项目ID。
    
    传入all_granted_eps表示查询所有有权限的企业项目资源；"0"表示查询默认企业项目资源；或者指定的企业项目ID下的资源。
  --id
    optional    string    query    负载均衡器的ID。
  --limit
    optional    integer    query    分页查询中每页的负载均衡器个数
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的负载均衡器的id。不指定时表示查询第一页。
  --member_address
    optional    string    query    负载均衡器的后端服务器的IP地址
  --member_device_id
    optional    string    query    负载均衡器的后端服务器对应的弹性云服务器ID
  --name
    optional    string    query    负载均衡器的名称。
  --operating_status
    optional    string    query    负载均衡器的操作状态。取值范围：可以为ONLINE、OFFLINE、DEGRADED、DISABLED或NO_MONITOR。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --provisioning_status
    optional    string    query    负载均衡器的配置状态。取值范围：可以为ACTIVE、PENDING_CREATE 或者ERROR。
  --vip_address
    optional    string    query    负载均衡器的内网IP。
  --vip_port_id
    optional    string    query    负载均衡器内网IP对应的端口ID。
  --vip_subnet_id
    optional    string    query    负载均衡器所在的子网IPv4子网ID。
  --vpc_id
    optional    string    query    负载均衡器所在的虚拟私有云ID。
```

## 请求示例

1. 执行 `hcloud ELB ListLoadbalancers/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListLoadbalancers/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "member_address": "value",
    "member_device_id": "value",
    "name": "value",
    "operating_status": "value",
    "page_reverse": true,
    "provisioning_status": "value",
    "vip_address": "value",
    "vip_port_id": "value",
    "vip_subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ELB ListLoadbalancers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loadbalancers.[N].id
    string    负载均衡器ID
  loadbalancers.[N].tenant_id
    string    负载均衡器所在的项目ID。
  loadbalancers.[N].name
    string    负载均衡器名称。
  loadbalancers.[N].description
    string    负载均衡器的描述信息
  loadbalancers.[N].vip_subnet_id
    string    负载均衡器所在的子网的IPv4子网ID。仅支持内网类型。
  loadbalancers.[N].vip_port_id
    string    负载均衡器虚拟IP对应的端口ID
  loadbalancers.[N].vip_address
    string    负载均衡器的虚拟IP。
  loadbalancers.[N].listeners.[N].id
    string    资源ID
  loadbalancers.[N].pools.[N].id
    string    资源ID
  loadbalancers.[N].provider
    string    负载均衡器的供应者名称。只支持vlb
  loadbalancers.[N].operating_status
    string    负载均衡器的操作状态
  loadbalancers.[N].provisioning_status
    string    负载均衡器的配置状态
  loadbalancers.[N].admin_state_up
    boolean    负载均衡器的管理状态。只支持设定为true，该字段的值无实际意义。
  loadbalancers.[N].created_at
    string    负载均衡器的创建时间
  loadbalancers.[N].updated_at
    string    负载均衡器的更新时间
  loadbalancers.[N].enterprise_project_id
    string    负载均衡器的企业项目ID。
  loadbalancers.[N].project_id
    string    负载均衡器所在的项目ID。
  loadbalancers.[N].tags.[N]
    array<string>    标签值
  loadbalancers.[N].publicips.[N].publicip_id
    string    弹性公网ip配置id
  loadbalancers.[N].publicips.[N].publicip_address
    string    IP地址
  loadbalancers.[N].publicips.[N].ip_version
    integer    IP版本信息。 取值范围：4和6 4：IPv4 6：IPv6
    
    [不支持IPv6，请勿设置为6。](tag:dt,dt_test)
  loadbalancers.[N].charge_mode
    string    收费模式。取值：
    
    flavor：按规格计费
    lcu：按使用量计费
    说明：弹性扩缩容实例该字段无效，按lcu收费；包周期实例该字段无效，按预付费收费。
  loadbalancers.[N].billing_info
    string    资源账单信息，取值：
        - 空：按需计费。
        - 非空：包周期计费，
    
    包周期计费billing_info字段的格式为：order_id:product_id:region_id:project_id。
  loadbalancers.[N].frozen_scene
    string    负载均衡器的冻结场景。若负载均衡器有多个冻结场景，用逗号分隔。取值：
    
    POLICE：公安冻结场景。
    ILLEGAL：违规冻结场景。
    VERIFY：客户未实名认证冻结场景。
    PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
    AREAR：欠费冻结场景。
  loadbalancers.[N].protection_status
    string    修改保护状态, 取值：
    - nonProtection: 不保护，默认值为nonProtection
    - consoleProtection: 控制台修改保护
  loadbalancers.[N].protection_reason
    string    设置保护的原因
    >仅当protection_status为consoleProtection时有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "loadbalancers": [
    {
      "admin_state_up": true,
      "billing_info": null,
      "charge_mode": "flavor",
      "created_at": "2022-11-17T08:39:16",
      "description": "",
      "enterprise_project_id": "0",
      "frozen_scene": null,
      "id": "00248fba-66d5-4676-9efe-95e4f3dcd4c2",
      "listeners": [],
      "name": "l4_loadbalancer",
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
      "updated_at": "2022-11-17T08:39:17",
      "vip_address": "192.168.0.224",
      "vip_port_id": "6537eff7-2e73-4186-943c-1b3007b6cdcf",
      "vip_subnet_id": "e6fc22c7-ee7b-4cf5-83be-627ff99bdb1a"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
