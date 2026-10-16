# UpdateVifPeer

更新虚拟接口对等体信息,包括远端子网，名字和描述等。 本接口只在支持Ipv6的区域开放，如需要使用请联系客服

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/vif-peers/{{vif_peer_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vif_peer_id
    required    string    path    虚拟接口对等体ID
  --vif_peer.description
    optional    string    body    VIF对等体名字描述信息
  --vif_peer.name
    optional    string    body    VIF对等体名字
  --vif_peer.remote_ep_group.[N]
    optional    array<string>    body    远端子网列表，记录用户侧的cidrs
```

## 请求示例

1. 执行 `hcloud DC UpdateVifPeer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateVifPeer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vif_peer": {
      "description": "value",
      "name": "value",
      "remote_ep_group": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "vif_peer_id": "value"
  }
}
```

```bash
hcloud DC UpdateVifPeer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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
      "20.1.1.0/24"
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
