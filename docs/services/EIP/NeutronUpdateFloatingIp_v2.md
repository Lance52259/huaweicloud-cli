# NeutronUpdateFloatingIp

更新浮动IP。
 更新时需在URL中给出浮动IP地址的ID。
 port_id 为空，则表示浮动IP从端口解绑。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`PUT /v2.0/floatingips/{{floatingip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --floatingip_id
    required    string    path    floatingip的ID
  --floatingip.port_id
    optional    string    body    端口id。
```

## 请求示例

```bash
hcloud EIP NeutronUpdateFloatingIp/v2 --cli-profile=profileName --floatingip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "floatingip": {
    "dns_domain": "compute.hwclouds-dns.com.",
    "dns_name": "ecs-88-99-103-61",
    "fixed_ip_address": null,
    "floating_ip_address": "88.88.215.205",
    "floating_network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975",
    "id": "b997e0d4-3359-4c74-8f88-bc0af81cd5a2",
    "port_id": null,
    "router_id": null,
    "status": "DOWN",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
