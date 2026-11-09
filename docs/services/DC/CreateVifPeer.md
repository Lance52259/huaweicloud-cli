# CreateVifPeer

每个虚拟接口可支持两个对等体，IPv4和IPv6对等体，在创建虚拟接口时默认创建IPv4对等体， 本接口一般用于增加ipv6对等体。创建虚拟接口对接体之后，可以通过虚拟接口查询配置结果 本接口只在支持Ipv6的区域开放，如需要使用请联系客服

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/vif-peers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vif_peer.address_family
    optional    string    body    接口的地址簇类型，ipv4，ipv6
  --vif_peer.bgp_asn
    optional    integer    body    BGP邻居的AS号
  --vif_peer.bgp_md5
    optional    string    body    BGP邻居的MD5密码
  --vif_peer.description
    optional    string    body    VIF对等体名字描述信息
  --vif_peer.local_gateway_ip
    optional    string    body    VIF对等体云侧接口地址
  --vif_peer.name
    optional    string    body    VIF对等体名字
  --vif_peer.remote_ep_group.[N]
    optional    array<string>    body    远端子网列表，记录租户侧的cidrs
  --vif_peer.remote_gateway_ip
    optional    string    body    VIF对等体客户侧接口地址
  --vif_peer.route_mode
    optional    string    body    路由模式：static/bgp
  --vif_peer.vif_id
    optional    string    body    vif对等体对应的虚拟接口ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC CreateVifPeer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateVifPeer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vif_peer": {
      "address_family": "string",
      "bgp_asn": 65000,
      "bgp_md5": "string",
      "description": "string",
      "local_gateway_ip": "string",
      "name": "peer-ipv4",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_ip": "string",
      "route_mode": "bgp",
      "vif_id": "0d0fdf63-f2c4-491c-8866-d504796189be"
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
hcloud DC CreateVifPeer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  vif_peer.id
    string    资源ID
  vif_peer.tenant_id
    string    归属租户ID
  vif_peer.name
    string    VIF对等体名字
  vif_peer.description
    string    VIF对等体名字描述信息
  vif_peer.address_family
    string    接口的地址簇类型，ipv4，ipv6
  vif_peer.local_gateway_ip
    string    VIF对等体云侧接口地址
  vif_peer.remote_gateway_ip
    string    VIF对等体客户侧接口地址
  vif_peer.route_mode
    string    路由模式：static/bgp
  vif_peer.bgp_asn
    integer    BGP邻居的AS号
  vif_peer.bgp_md5
    string    BGP邻居的MD5密码
  vif_peer.remote_ep_group.[N]
    array<string>    远端子网列表，记录租户侧的cidrs
  vif_peer.service_ep_group.[N]
    array<string>    该字段用于公网专线接口,表示租户可以访问云上公网服务地址列表
  vif_peer.device_id
    string    归属的设备ID
  vif_peer.bgp_route_limit
    integer    BGP的路由配置规格
  vif_peer.bgp_status
    string    接口BGP协议状态,如果是静态路由接口则状态为 null
  vif_peer.status
    string    VIF对等体状态
  vif_peer.vif_id
    string    vif对等体对应的虚拟接口ID
  vif_peer.receive_route_num
    integer    路由模式为bgp：receive_route_num值为接收搭配BGP的路由数目；
    路由模式为static：该字段无意义，值为-1；
    注：若早期接入云的部分用户无法获取该字段信息，如需要请联系客服迁移专线端口。
  vif_peer.enable_nqa
    boolean    是否使能nqa功能：true或false
  vif_peer.enable_bfd
    boolean    是否使能bfd功能：true或false
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "vif_peer": {
    "address_family": "ipv4",
    "bgp_asn": null,
    "bgp_md5": null,
    "bgp_route_limit": 100,
    "bgp_status": null,
    "description": "mytest",
    "id": "4c95de3e-9f75-4357-9c79-b22498dd71c7",
    "local_gateway_ip": "12.3.4.1/30",
    "name": "vif-0819",
    "receive_route_num": -1,
    "remote_ep_group": [
      "12.3.4.0/30 172.56.0.0/16"
    ],
    "remote_gateway_ip": "12.3.4.2/30",
    "route_mode": "static",
    "status": "ACTIVE",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "vif_id": "5d6c17bc-0ebe-420b-8734-21f519e9d7ad"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
