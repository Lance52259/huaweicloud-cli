# AttachVipBandwidth

IPv6虚拟IP或者IPv6私网IP绑定带宽，支持公网访问。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/vports/{{vport_id}}/bandwidth/attach`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vport_id
    required    string    path    IPv6虚拟IP或者IPv6私网IP ID。
  --bandwidth_id
    required    string    body    带宽ID。
```

## 请求示例

```bash
hcloud IEC AttachVipBandwidth --cli-profile=profileName --vport_id=value --bandwidth_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vport.ipv6_bandwidth_id
    string    IPv6带宽ID。
  vport.port_id
    string    IPv6虚拟IP或私网IP ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vport": {
    "ipv6_bandwidth_id": "27abccbb-9a50-49d6-8b0a-1008af57409d",
    "port_id": "d88eb9ef-46d7-46d7-bf6e-6ec4a6d3cead"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
