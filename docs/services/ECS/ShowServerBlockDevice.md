# ShowServerBlockDevice

查询弹性云服务器挂载的单个磁盘信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}/block_device/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --volume_id
    required    string    path    云硬盘ID，UUID格式。
```

## 请求示例

```bash
hcloud ECS ShowServerBlockDevice --cli-profile=profileName --project_id=value --server_id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumeAttachment.bootIndex
    integer    云硬盘启动顺序。
    
    - 0为系统盘。
    
    - 非0为数据盘
  volumeAttachment.pciAddress
    string    pci地址。
  volumeAttachment.volumeId
    string    云硬盘ID，UUID格式。
  volumeAttachment.device
    string    云硬盘挂载盘符，即磁盘挂载点。
  volumeAttachment.serverId
    string    弹性云服务器ID，UUID格式。
  volumeAttachment.id
    string    挂载ID，与云硬盘ID相同。UUID格式。
  volumeAttachment.size
    integer    云硬盘大小，单位GB。
  volumeAttachment.bus
    string    磁盘总线类型 。
    
    取值范围：virtio、scsi
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumeAttachment": {
    "bootIndex": 0,
    "bus": "virtio",
    "device": "/dev/vda",
    "id": "bb286b2e-4f3b-4ca0-b7ec-d99df302b011",
    "pciAddress": "",
    "serverId": "da2460e1-8ffd-448a-9b92-c871e6dde6b7",
    "size": 1,
    "volumeId": "bb286b2e-4f3b-4ca0-b7ec-d99df302b011"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
