# NovaShowServerInterface

根据网卡ID，查询云服务器网卡信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/os-interface/{{port_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    path    网卡port id
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaShowServerInterface --cli-profile=profileName --project_id=value --port_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interfaceAttachment.fixed_ips.[N].ip_address
    string    网卡私网IP信息。
  interfaceAttachment.fixed_ips.[N].subnet_id
    string    网卡私网IP对应子网信息。
  interfaceAttachment.mac_addr
    string    网卡Mac地址信息。
  interfaceAttachment.net_id
    string    网卡端口所属网络ID。
  interfaceAttachment.port_id
    string    网卡端口ID。
  interfaceAttachment.port_state
    string    网卡端口状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interfaceAttachment": {
    "fixed_ips": [
      {
        "ip_address": "192.168.1.3",
        "subnet_id": "f8a6e8f8-c2ec-497c-9f23-da9616de54ef"
      }
    ],
    "mac_addr": "fa:16:3e:4c:2c:30",
    "net_id": "3cb9bc59-5699-4588-a4b1-b87f96708bc6",
    "port_id": "ce531f90-199f-48c0-816c-13e38010b442",
    "port_state": "ACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
