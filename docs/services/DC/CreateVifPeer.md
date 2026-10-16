# CreateVifPeer

每个虚拟接口可支持两个对等体，IPv4和IPv6对等体，在创建虚拟接口时默认创建IPv4对等体， 本接口一般用于增加ipv6对等体。创建虚拟接口对接体之后，可以通过虚拟接口查询配置结果 本接口只在支持Ipv6的区域开放，如需要使用请联系客服

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/vif-peers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DC CreateVifPeer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateVifPeer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vif_peer": {
      "address_family": "value",
      "bgp_asn": 1,
      "bgp_md5": "value",
      "description": "value",
      "local_gateway_ip": "value",
      "name": "value",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_ip": "value",
      "route_mode": "value",
      "vif_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreateVifPeer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
