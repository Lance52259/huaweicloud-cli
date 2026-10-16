# ListServerBlockDevices

查询弹性云服务器挂载的磁盘信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}/block_device`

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
hcloud ECS ListServerBlockDevices --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachableQuantity.free_scsi
    integer    云服务器可挂载scsi类型磁盘数量。
  attachableQuantity.free_blk
    integer    云服务器可挂载virtio_blk类型磁盘数量。
  attachableQuantity.free_disk
    integer    云服务器可挂载磁盘总数。
  volumeAttachments.[N].bootIndex
    integer    云硬盘启动顺序。
    
    - 0为系统盘。
    
    - 非0为数据盘
  volumeAttachments.[N].pciAddress
    string    pci地址。
  volumeAttachments.[N].volumeId
    string    云硬盘ID，UUID格式。
  volumeAttachments.[N].device
    string    云硬盘挂载盘符，即磁盘挂载点。
  volumeAttachments.[N].serverId
    string    弹性云服务器ID，UUID格式。
  volumeAttachments.[N].id
    string    挂载ID，与云硬盘ID相同。UUID格式。
  volumeAttachments.[N].size
    integer    云硬盘大小，单位GB。
  volumeAttachments.[N].bus
    string    磁盘总线类型 。
    
    取值范围：virtio、scsi
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachableQuantity": {
    "free_blk": 15,
    "free_disk": 23,
    "free_scsi": 23
  },
  "volumeAttachments": [
    {
      "bootIndex": 0,
      "bus": "virtio",
      "device": "/dev/vda",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "pciAddress": "0000:02:01.0",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "size": "40",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
    },
    {
      "bootIndex": 1,
      "bus": "virtio",
      "device": "/dev/vdb",
      "id": "a26887c6-c47b-4654-abb5-asdf234r234r",
      "pciAddress": "0000:02:02.0",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "size": "10",
      "volumeId": "a26887c6-c47b-4654-abb5-asdf234r234r"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
