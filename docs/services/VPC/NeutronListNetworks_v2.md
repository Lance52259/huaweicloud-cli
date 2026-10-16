# NeutronListNetworks

查询提交请求的租户的所有网络，单次查询最多返回2000条数据，超过2000后会返回分页标记。分页查询请参考分页查询。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --admin_state_up
    optional    boolean    query    按照网络的管理状态过滤查询，取值范围：true or false
  --id
    optional    string    query    按照网络对应的ID过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    按照网络的名称过滤查询
  --provider:network_type
    optional    string    query    按照网络的类型过滤查询
  --router:external
    optional    boolean    query    按照网络是否外部网络过滤查询，取值范围：true or false
  --shared
    optional    boolean    query    按照网络是否支持跨租户共享过滤查询，取值范围：true or false
  --status
    optional    string    query    按照网络的状态过滤查询，取值范围：ACTIVE、ERROR、DOWN
  --tenant_id
    optional    string    query    按照network所属的项目ID过滤
```

## 请求示例

1. 执行 `hcloud VPC NeutronListNetworks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListNetworks/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "admin_state_up": true,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "provider:network_type": "value",
    "router:external": true,
    "shared": true,
    "status": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListNetworks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  networks.[N].id
    string    网络ID
  networks.[N].status
    string    功能说明：网络状态
    取值范围：ACTIVE，DOWN，BUILD或ERROR
  networks.[N].name
    string    功能说明：网络名称
    取值范围：0-255个字符
  networks.[N].subnets.[N]
    array<string>    功能说明：网络关联的子网ID列表
    约束：一个network仅支持关联一个 subnet。
  networks.[N].router:external
    boolean    功能说明：扩展属性，是否外部网络
    取值范围：true、false
    约束：不支持设置和更新
  networks.[N].admin_state_up
    boolean    功能说明：资源的管理状态
    取值范围：true、false
    约束：只支持true
  networks.[N].shared
    boolean    功能说明：是否支持跨租户共享此资源
    取值范围：true(共享)、false(非共享)
    约束：不支持设置和更新
  networks.[N].tenant_id
    string    项目ID
  networks.[N].provider:network_type
    string    功能说明：扩展属性，网络类型（支持vxlan, geneve）
    取值范围：vxlan，geneve
  networks.[N].availability_zone_hints.[N]
    array<string>    功能说明：本网络的候选可用域
  networks.[N].availability_zones.[N]
    array<string>    功能说明：本网络的可用域。
    取值范围：当前region下的可用域
  networks.[N].port_security_enabled
    boolean    功能说明：端口安全使能标记
    取值范围：true（启用）、false（禁用）
    约束：如果不使能，则network下所有虚机的安全组和dhcp防欺骗不生效
  networks.[N].dns_domain
    string    功能说明：默认内网DNS域地址
    约束：系统自动生成维护，不支持设置和更新
  networks.[N].project_id
    string    项目ID
  networks.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  networks.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  networks_links.[N].href
    string    API链接
  networks_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networks": [
    {
      "admin_state_up": true,
      "availability_zone_hints": [],
      "availability_zones": [
        "az1.dc1",
        "kvmxen.dc1",
        "dc2",
        "ceshishouqing"
      ],
      "created_at": "2019-04-02T07:57:00",
      "dns_domain": "southchina.compute.internal.",
      "id": "053b3abe-2ff4-4192-bf08-4b239210b847",
      "name": "test",
      "port_security_enabled": true,
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "provider:network_type": "vxlan",
      "router:external": false,
      "shared": false,
      "status": "ACTIVE",
      "subnets": [],
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2019-04-02T07:57:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
