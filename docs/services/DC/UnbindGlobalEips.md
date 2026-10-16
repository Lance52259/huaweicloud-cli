# UnbindGlobalEips

解绑GEIP

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/connect-gateways/{{connect_gateway_id}}/unbinding-global-eips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connect_gateway_id
    required    string    path    互联网关ID
  --global_eips.[N].global_eip_id
    optional    string    body    全局弹性公网IP的ID
```

## 请求示例

```bash
hcloud DC UnbindGlobalEips --cli-profile=profileName --project_id=value --connect_gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  global_eips
    string    -
  global_eips.address_family
    string    geip的地址簇
  global_eips.cidr
    string    geip的地址ip/mask
  global_eips.created_time
    string    geip绑定时间
  global_eips.error_message
    string    geip绑定失败的原因
  global_eips.gcb_id
    string    带宽包的id
  global_eips.global_eip_id
    string    geip的id
  global_eips.global_eip_segment_id
    string    网段geip的id
  global_eips.ie_vtep_ip
    string    CloudPond的集群vtepIp
  global_eips.status
    string    geip的绑定状态
  global_eips.type
    string    geip类型：IP_ADDRESS/IP_SEGMENT
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eips": {
    "address_family": "string",
    "cidr": "string",
    "created_time": "string",
    "error_message": "string",
    "gcb_id": "string",
    "global_eip_id": "string",
    "global_eip_segment_id": "string",
    "ie_vtep_ip": "string",
    "status": "ACTIVE",
    "type": "IP_ADDRESS"
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
