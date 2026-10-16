# ShowBaremetalServerInterfaceAttachments

查询裸金属服务器的网卡信息，比如网卡的IP地址、MAC地址

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/{{server_id}}/os-interface`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID
```

## 请求示例

```bash
hcloud BMS ShowBaremetalServerInterfaceAttachments --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interfaceAttachments.[N].port_state
    string    网卡端口状态。取值为：ACTIVE、BUILD、DOWN
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    网卡私网IP对应子网的子网ID（subnet_id）。
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    网卡私网IP信息
  interfaceAttachments.[N].net_id
    string    网卡端口所属子网的网络ID（network_id）。
  interfaceAttachments.[N].port_id
    string    网卡端口ID。
  interfaceAttachments.[N].mac_addr
    string    网卡Mac地址信息
  interfaceAttachments.[N].driver_mode
    string    从guest os中，网卡的驱动类型
  interfaceAttachments.[N].pci_address
    string    弹性网卡在Linux GuestOS里的BDF号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interfaceAttachments": [
    {
      "fixed_ips": [
        {
          "ip_address": "192.168.1.147",
          "subnet_id": "a5052101-11e1-4f3d-a5fa-f6ba6791219c"
        }
      ],
      "mac_addr": "fa:16:3e:3b:58:fc",
      "net_id": "ad0fadbf-4bc1-472c-a030-5310e53b3818",
      "port_id": "bb585b04-f2a2-4528-9064-fd0aeb4e15a9",
      "port_state": "ACTIVE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
