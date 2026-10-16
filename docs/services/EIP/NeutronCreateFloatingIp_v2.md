# NeutronCreateFloatingIp

创建浮动IP的外部网络UUID，请使用GET /v2.0/networks?router:external=True或neutron net-external-list方式获取。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/floatingips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --floatingip.floating_network_id
    required    string    body    外部网络的id。只能使用固定的外网，外部网络的信息请通过GET /v2.0/networks?router:external=True或GET /v2.0/networks?name={floating_network}或neutron net-external-list方式查询。
  --floatingip.fixed_ip_address
    optional    string    body    关联端口的私有IP地址。
  --floatingip.floating_ip_address
    optional    string    body    浮动IP地址。
  --floatingip.port_id
    optional    string    body    端口id
```

## 请求示例

1. 执行 `hcloud EIP NeutronCreateFloatingIp/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP NeutronCreateFloatingIp/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "floatingip": {
      "fixed_ip_address": "value",
      "floating_ip_address": "value",
      "floating_network_id": "value",
      "port_id": "value"
    }
  }
}
```

```bash
hcloud EIP NeutronCreateFloatingIp/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  floatingip.fixed_ip_address
    string    关联端口的私有IP地址。
  floatingip.floating_ip_address
    string    浮动IP地址。
  floatingip.floating_network_id
    string    外部网络的id。只能使用固定的外网，外部网络的信息请通过GET /v2.0/networks?router:external=True或GET /v2.0/networks?name={floating_network}或neutron net-external-list方式查询。
  floatingip.id
    string    浮动IP地址的id。
  floatingip.port_id
    string    端口id。
  floatingip.router_id
    string    所属路由器id。
  floatingip.status
    string    网络状态，可以为ACTIVE， DOWN或ERROR。
     DOWN：未绑定
     ACTIVE：绑定
     ERROR：异常
  floatingip.tenant_id
    string    项目id。
  floatingip.dns_name
    string    DNS名称(目前仅广州局点支持)
  floatingip.dns_domain
    string    DNS域地址(目前仅广州局点支持)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "floatingip": {
    "dns_domain": "compute.hwclouds-dns.com.",
    "dns_name": "ecs-88-99-103-61",
    "fixed_ip_address": null,
    "floating_ip_address": "88.88.215.205",
    "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
    "id": "1a3a2818-d9b4-4a9c-8a19-5252c499d1cd",
    "port_id": null,
    "router_id": null,
    "status": "DOWN",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
