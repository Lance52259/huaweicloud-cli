# NeutronUpdateNetwork

更新网络

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/networks/{{network_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --network_id
    required    string    path    网络ID
  --network.admin_state_up
    optional    boolean    body    功能说明：资源的管理状态
    取值范围：true、false
    约束：只支持true
  --network.name
    optional    string    body    功能说明：网络名称
    取值范围：0-255个字符
    约束：不能为admin_external_net
  --network.port_security_enabled
    optional    boolean    body    功能说明：端口安全使能标记
    取值范围：true(启用)、false(禁用)
    约束：如果不使能，则network下所有虚机的安全组和dhcp防欺骗不生效
```

## 请求示例

1. 执行 `hcloud VPC NeutronUpdateNetwork/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronUpdateNetwork/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "network": {
      "admin_state_up": true,
      "name": "value",
      "port_security_enabled": true
    }
  },
  "path": {
    "network_id": "value"
  }
}
```

```bash
hcloud VPC NeutronUpdateNetwork/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network.id
    string    网络ID
  network.status
    string    功能说明：网络状态
    取值范围：ACTIVE，DOWN，BUILD或ERROR
  network.name
    string    功能说明：网络名称
    取值范围：0-255个字符
  network.subnets.[N]
    array<string>    功能说明：网络关联的子网ID列表
    约束：一个network仅支持关联一个 subnet。
  network.router:external
    boolean    功能说明：扩展属性，是否外部网络
    取值范围：true、false
    约束：不支持设置和更新
  network.admin_state_up
    boolean    功能说明：资源的管理状态
    取值范围：true、false
    约束：只支持true
  network.shared
    boolean    功能说明：是否支持跨租户共享此资源
    取值范围：true(共享)、false(非共享)
    约束：不支持设置和更新
  network.tenant_id
    string    项目ID
  network.provider:network_type
    string    功能说明：扩展属性，网络类型（支持vxlan, geneve）
    取值范围：vxlan，geneve
  network.availability_zone_hints.[N]
    array<string>    功能说明：本网络的候选可用域
  network.availability_zones.[N]
    array<string>    功能说明：本网络的可用域。
    取值范围：当前region下的可用域
  network.port_security_enabled
    boolean    功能说明：端口安全使能标记
    取值范围：true（启用）、false（禁用）
    约束：如果不使能，则network下所有虚机的安全组和dhcp防欺骗不生效
  network.dns_domain
    string    功能说明：默认内网DNS域地址
    约束：系统自动生成维护，不支持设置和更新
  network.project_id
    string    项目ID
  network.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  network.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network": {
    "admin_state_up": true,
    "availability_zone_hints": [],
    "availability_zones": [
      "az2.dc2",
      "az5.dc5"
    ],
    "id": "c360322d-5315-45d7-b7d2-481f98c56edb",
    "name": "network-test02",
    "port_security_enabled": true,
    "provider:network_type": "vxlan",
    "router:external": false,
    "shared": false,
    "status": "ACTIVE",
    "subnets": [],
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
