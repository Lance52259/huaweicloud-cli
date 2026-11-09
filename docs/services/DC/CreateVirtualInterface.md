# CreateVirtualInterface

虚拟接口配置物理专线上与客户互联的IP和路由等相关信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/virtual-interfaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virtual_interface.bandwidth
    required    integer    body    虚拟接口接入带宽
  --virtual_interface.route_mode
    required    string    body    路由模式：static/bgp
  --virtual_interface.type
    required    string    body    虚拟接口的类型,private
  --virtual_interface.vlan
    required    integer    body    对接客户侧vlan。当关联物理连接选择托管专线时，vlan需要和托管专线保持一致。
  --virtual_interface.address_family
    optional    string    body    接口的地址簇类型，ipv4，ipv6
  --virtual_interface.bgp_asn
    optional    integer    body    客户侧BGP邻居的AS号
  --virtual_interface.bgp_md5
    optional    string    body    BGP邻居的MD5密码
  --virtual_interface.description
    optional    string    body    虚拟接口描述信息
  --virtual_interface.direct_connect_id
    optional    string    body    虚拟接口关联的物理专线ID。在创建虚拟接口时，需要关联direct_connect_id或lag_id，当LAG功能在当前局点不支持时，该参数为必选。
  --virtual_interface.enable_bfd
    optional    boolean    body    是否使能bfd功能：true或false。[（预留字段暂不支持）](tag:dt)
  --virtual_interface.enable_nqa
    optional    boolean    body    是否使能nqa功能：true或false。[（预留字段暂不支持）](tag:dt)
  --virtual_interface.enterprise_project_id
    optional    string    body    实例所属企业项目ID
  --virtual_interface.gateway_id
    optional    string    body    虚拟接口关联的网关的ID。
    当虚拟接口接入网关类型为全域接入网关时该参数必填，gateway_id值为全域接入网关的id
  --virtual_interface.lag_id
    optional    string    body    虚拟接口关联的链路聚合组ID
  --virtual_interface.local_gateway_v4_ip
    optional    string    body    云侧网关IPv4接口地址,如果address_family是IPv4，是必选参数
  --virtual_interface.local_gateway_v6_ip
    optional    string    body    云侧网关IPv6接口地址,如果address_family是IPv6，是必选参数
  --virtual_interface.name
    optional    string    body    虚拟接口名字
  --virtual_interface.priority
    optional    string    body    虚拟接口的优先级，支持两种优先级状态normal和low。 接口优先级相同时表示负载关系，接口优先级不同时表示主备关系，出云流量优先转到优先级更高的normal接口。 目前仅BGP模式接口支持。
  --virtual_interface.remote_ep_group.[N]
    optional    array<string>    body    远端子网列表，记录租户侧的cidrs
  --virtual_interface.remote_gateway_v4_ip
    optional    string    body    客户侧网关IPv4接口地址,如果address_family是IPv4，是必选参数
  --virtual_interface.remote_gateway_v6_ip
    optional    string    body    客户侧网关IPv6接口地址,如果address_family是IPv6，是必选参数
  --virtual_interface.resource_tenant_id
    optional    string    body    目标的租户的ID,用于跨租户创建虚拟接口场景
  --virtual_interface.service_ep_group.[N]
    optional    array<string>    body    访问公网服务的子网列表
  --virtual_interface.service_type
    optional    string    body    接入网关类型：VGW/GDGW/LGW
  --virtual_interface.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --virtual_interface.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --virtual_interface.vgw_id
    optional    string    body    虚拟接口连接的虚拟网关的ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC CreateVirtualInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateVirtualInterface --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "virtual_interface": {
      "address_family": "string",
      "bandwidth": 0,
      "bgp_asn": 65000,
      "bgp_md5": "string",
      "description": "string",
      "direct_connect_id": "string",
      "enable_bfd": true,
      "enable_nqa": true,
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "gateway_id": "string",
      "lag_id": "string",
      "local_gateway_v4_ip": "string",
      "local_gateway_v6_ip": "string",
      "name": "string",
      "priority": "normal",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_v4_ip": "string",
      "remote_gateway_v6_ip": "string",
      "resource_tenant_id": "string",
      "route_mode": "static",
      "service_ep_group": [
        {}
      ],
      "service_type": "VGW",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "type": "private",
      "vgw_id": "string",
      "vlan": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC CreateVirtualInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    操作请求ID
  virtual_interface.id
    string    虚拟接口的ID
  virtual_interface.name
    string    虚拟接口的名字
  virtual_interface.admin_state_up
    boolean    管理状态：true或false
  virtual_interface.bandwidth
    integer    虚拟接口接入带宽
  virtual_interface.create_time
    string    虚拟接口创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  virtual_interface.update_time
    string    虚拟接口修改时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  virtual_interface.description
    string    虚拟接口的描述
  virtual_interface.direct_connect_id
    string    物理专线的ID
  virtual_interface.service_type
    string    接入网关的类型：包括VGW,GDGW,LGW等
  virtual_interface.status
    string    操作状态，合法值是：ACTIVE，DOWN，BUILD，ERROR，PENDING_CREATE，PENDING_UPDATE，PENDING_DELETE，DELETED，AUTHORIZATION，REJECTED
  virtual_interface.tenant_id
    string    租户ID
  virtual_interface.type
    string    表示接口类型：private
  virtual_interface.vgw_id
    string    虚拟网关的ID
  virtual_interface.vlan
    integer    同用户网关对接的vlan, 配置范围0-3999
  virtual_interface.route_limit
    integer    VIF远端子网路由配置规格
  virtual_interface.enable_nqa
    boolean    是否使能nqa功能：true或false
  virtual_interface.enable_bfd
    boolean    是否使能bfd功能：true或false
  virtual_interface.lag_id
    string    VIF关联的链路聚合组ID
  virtual_interface.device_id
    string    归属的设备ID
  virtual_interface.enterprise_project_id
    string    实例所属企业项目ID
  virtual_interface.tags.[N].key
    string    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  virtual_interface.tags.[N].value
    string    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  virtual_interface.local_gateway_v4_ip
    string    云侧网关IPv4接口地址，该字段现已经移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.remote_gateway_v4_ip
    string    客户侧网关IPv4接口地址，该字段现已经移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.ies_id
    string    归属的CloudPond站点的ID[（功能暂不支持）](tag:dt)
  virtual_interface.reason
    string    如果资源的状态是Error的情况下，该参数会显示相关错误信息。
  virtual_interface.rate_limit
    boolean    标识虚拟接口是否开启限速
  virtual_interface.address_family
    string    接口的地址簇类型，ipv4，ipv6。该字段现已迁移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.local_gateway_v6_ip
    string    云侧网关IPv6接口地址，该字段现已迁移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.remote_gateway_v6_ip
    string    客户侧网关IPv6接口地址，该字段现已迁移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.lgw_id
    string    本地网关的ID，用于CloudPond场景。[（功能暂不支持）](tag:dt)
  virtual_interface.gateway_id
    string    虚拟接口关联的网关的ID
  virtual_interface.remote_ep_group.[N]
    array<string>    远端子网列表，记录租户侧的cidrs。该字段现已迁移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.service_ep_group.[N]
    array<string>    该字段用于公网专线接口，表示租户可以访问云上公网服务地址列表。该字段现已迁移到vifpeer参数列表中，未来将会废弃。
  virtual_interface.bgp_route_limit
    integer    BGP的路由配置规格
  virtual_interface.priority
    string    虚拟接口的优先级，支持两种优先级状态normal和low。
    接口优先级相同时表示负载关系，接口优先级不同时表示主备关系，出云流量优先转到优先级更高的normal接口。
    目前仅BGP模式接口支持。
  virtual_interface.vif_peers.[N].id
    string    资源ID
  virtual_interface.vif_peers.[N].tenant_id
    string    归属租户ID
  virtual_interface.vif_peers.[N].name
    string    VIF对等体名字
  virtual_interface.vif_peers.[N].description
    string    VIF对等体名字描述信息
  virtual_interface.vif_peers.[N].address_family
    string    接口的地址簇类型，ipv4，ipv6
  virtual_interface.vif_peers.[N].local_gateway_ip
    string    VIF对等体云侧接口地址
  virtual_interface.vif_peers.[N].remote_gateway_ip
    string    VIF对等体客户侧接口地址
  virtual_interface.vif_peers.[N].route_mode
    string    路由模式：static/bgp
  virtual_interface.vif_peers.[N].bgp_asn
    integer    BGP邻居的AS号
  virtual_interface.vif_peers.[N].bgp_md5
    string    BGP邻居的MD5密码
  virtual_interface.vif_peers.[N].remote_ep_group.[N]
    array<string>    远端子网列表，记录租户侧的cidrs
  virtual_interface.vif_peers.[N].service_ep_group.[N]
    array<string>    该字段用于公网专线接口,表示租户可以访问云上公网服务地址列表
  virtual_interface.vif_peers.[N].device_id
    string    归属的设备ID
  virtual_interface.vif_peers.[N].bgp_route_limit
    integer    BGP的路由配置规格
  virtual_interface.vif_peers.[N].bgp_status
    string    接口BGP协议状态,如果是静态路由接口则状态为 null
  virtual_interface.vif_peers.[N].status
    string    VIF对等体状态
  virtual_interface.vif_peers.[N].vif_id
    string    vif对等体对应的虚拟接口ID
  virtual_interface.vif_peers.[N].receive_route_num
    integer    路由模式为bgp：receive_route_num值为接收搭配BGP的路由数目；
    路由模式为static：该字段无意义，值为-1；
    注：若早期接入云的部分用户无法获取该字段信息，如需要请联系客服迁移专线端口。
  virtual_interface.vif_peers.[N].enable_nqa
    boolean    是否使能nqa功能：true或false
  virtual_interface.vif_peers.[N].enable_bfd
    boolean    是否使能bfd功能：true或false
  virtual_interface.extend_attribute.ha_type
    string    虚拟接口的可用性检测类型。取值范围：
    - nqa：网络质量分析
    - bfd：双向转发检测
  virtual_interface.extend_attribute.ha_mode
    string    虚拟接口可用性检测的配置模式。取值范围：
    - auto_single：自动单跳bfd
    - auto_multi：自动多跳bfd
    - static_single：静态单跳bfd
    - static_multi：静态多跳bfd
    - enhance_nqa：增强型nqa
  virtual_interface.extend_attribute.detect_multiplier
    integer    检测的重试次数
  virtual_interface.extend_attribute.min_rx_interval
    integer    检测的接收时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  virtual_interface.extend_attribute.min_tx_interval
    integer    检测的发送时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  virtual_interface.extend_attribute.remote_disclaim
    integer    检测的远端的标识，用于静态BFD
  virtual_interface.extend_attribute.local_disclaim
    integer    检测的本端的标识，用于静态BFD
  virtual_interface.extend_attribute.ipv6_remote_disclaim
    integer    检测的远端的标识，用于静态ipv6 BFD
  virtual_interface.extend_attribute.ipv6_local_disclaim
    integer    检测的本端的标识，用于静态ipv6 BFD
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interface": {
    "admin_state_up": true,
    "bandwidth": 2,
    "create_time": "2022-08-19T11:28:06.000Z",
    "description": "mytest",
    "device_id": "18.9.215.131",
    "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
    "enable_bfd": false,
    "enable_nqa": false,
    "enterprise_project_id": "0",
    "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
    "ies_id": null,
    "lag_id": null,
    "lgw_id": null,
    "local_gateway_v4_ip": "1.1.1.1/30",
    "local_gateway_v6_ip": null,
    "name": "vif-0819",
    "priority": "normal",
    "rate_limit": false,
    "reason": null,
    "remote_gateway_v4_ip": "1.1.1.2/30",
    "remote_gateway_v6_ip": null,
    "route_limit": 50,
    "service_type": "VGW",
    "status": "ACTIVE",
    "tenant_id": "0605768a3300d5762f82c01180692873",
    "type": "private",
    "update_time": "2022-08-19T11:28:06.000Z",
    "vgw_id": "8a47064a-f34c-4f94-b7fe-cac456c9b37b",
    "vif_peers": [
      {
        "address_family": "ipv4",
        "bgp_asn": null,
        "bgp_md5": null,
        "bgp_route_limit": 100,
        "bgp_status": null,
        "description": "",
        "device_id": "18.9.215.131",
        "enable_bfd": false,
        "enable_nqa": false,
        "id": "c768eb52-12a8-4859-9b43-81194643040c",
        "local_gateway_ip": "1.1.1.1/30",
        "name": "vif-0819",
        "receive_route_num": -1,
        "remote_ep_group": [
          "1.1.2.0/30"
        ],
        "remote_gateway_ip": "1.1.1.2/30",
        "route_mode": "static",
        "service_ep_group": null,
        "status": "ACTIVE",
        "tenant_id": "0605768a3300d5762f82c01180692873",
        "vif_id": "0d0fdf63-f2c4-491c-8866-d504796189be"
      }
    ],
    "vlan": 332
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
