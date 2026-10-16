# ShowServerAttachableNicNum

查询虚拟机可挂载网卡

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface_extension`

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
hcloud ECS ShowServerAttachableNicNum --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachableQuantity.free_efi_nic
    integer    -
  attachableQuantity.free_scsi
    integer    -
  attachableQuantity.free_blk
    integer    -
  attachableQuantity.free_disk
    integer    -
  attachableQuantity.free_nic
    integer    -
  interfaceAttachments.[N].preserve_on_delete
    boolean    -
  interfaceAttachments.[N].port_state
    string    -
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    -
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    -
  interfaceAttachments.[N].net_id
    string    -
  interfaceAttachments.[N].port_id
    string    -
  interfaceAttachments.[N].mac_addr
    string    -
  interfaceAttachments.[N].delete_on_termination
    boolean    -
  interfaceAttachments.[N].driver_mode
    string    -
  interfaceAttachments.[N].min_rate
    integer    -
  interfaceAttachments.[N].multiqueue_num
    integer    -
  interfaceAttachments.[N].pci_address
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachableQuantity": {
    "free_blk": 0,
    "free_disk": 0,
    "free_efi_nic": 0,
    "free_nic": 0,
    "free_scsi": 0
  },
  "interfaceAttachments": [
    {
      "delete_on_termination": true,
      "driver_mode": "string",
      "fixed_ips": [
        {
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "mac_addr": "string",
      "min_rate": 0,
      "multiqueue_num": 0,
      "net_id": "string",
      "pci_address": "string",
      "port_id": "string",
      "port_state": "string",
      "preserve_on_delete": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
