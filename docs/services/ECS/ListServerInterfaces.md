# ListServerInterfaces

查询云服务器网卡信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS ListServerInterfaces --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachableQuantity.free_nic
    integer    云服务器剩余可挂载网卡数量
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    网卡私网IP信息。
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    网卡私网IP对应子网信息。
  interfaceAttachments.[N].mac_addr
    string    网卡Mac地址信息。
  interfaceAttachments.[N].net_id
    string    网卡端口所属网络ID。
  interfaceAttachments.[N].port_id
    string    网卡端口ID。
  interfaceAttachments.[N].port_state
    string    网卡端口状态。
  interfaceAttachments.[N].delete_on_termination
    boolean    卸载网卡时，是否删除网卡。
  interfaceAttachments.[N].driver_mode
    string    从guest os中，网卡的驱动类型。可选值为virtio和hinic，默认为virtio
  interfaceAttachments.[N].min_rate
    integer    网卡带宽下限。
  interfaceAttachments.[N].multiqueue_num
    integer    网卡多队列个数。
  interfaceAttachments.[N].pci_address
    string    弹性网卡在Linux GuestOS里的BDF号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachableQuantity": {
    "free_nic": 11
  },
  "interfaceAttachments": [
    {
      "delete_on_termination": false,
      "driver_mode": null,
      "fixed_ips": [
        {
          "ip_address": "192.168.0.33",
          "subnet_id": "ba31e1f5-fa76-4530-862c-5176fad033cf"
        }
      ],
      "mac_addr": "fa:16:3e:45:65:c4",
      "min_rate": null,
      "multiqueue_num": null,
      "net_id": "610a4af2-1d90-4d2b-8057-dc238b26febf",
      "port_id": "04819c0a-6a07-44b6-945e-fb932071888e",
      "port_state": "ACTIVE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
