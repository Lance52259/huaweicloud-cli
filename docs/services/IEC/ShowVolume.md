# ShowVolume

查询硬盘详情。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudvolumes/{{volume_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --volume_id
    required    string    path    磁盘ID。
```

## 请求示例

```bash
hcloud IEC ShowVolume --cli-profile=profileName --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume.id
    string    硬盘ID。
  volume.status
    string    磁盘状态。
  volume.size
    integer    磁盘大小。
  volume.availability_zone
    string    硬盘所属的AZ信息。
  volume.attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volume.attachments.[N].device
    string    挂载点。
  volume.attachments.[N].host_name
    string    边缘硬盘挂载到的边缘实例对应的物理主机的名称。
  volume.attachments.[N].id
    string    挂载的资源ID。
  volume.attachments.[N].server_id
    string    硬盘挂载到的边缘实例的ID。
  volume.attachments.[N].volume_id
    string    磁盘ID。
  volume.name
    string    磁盘名称。
  volume.description
    string    描述。
  volume.volume_type
    string    磁盘类型。
  volume.bootable
    string    显示这个卷是否可启动。
  volume.encrypted
    boolean    显示该卷是否已被加密。
  volume.multiattach
    boolean    磁盘是否多挂载。
  volume.metadata.{*}
    string    硬盘的元数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume": {
    "attachments": [
      {
        "attachment_id": "83e647b7-01a4-4c38-9108-ed83989f0a9a",
        "device": "/dev/vda",
        "host_name": "",
        "id": "48eb38f5-da62-42f3-a19e-f4fe58f92e5e",
        "server_id": "51aff40b-3adf-4048-b18e-f11cbd76b02f",
        "volume_id": "48eb38f5-da62-42f3-a19e-f4fe58f92e5e"
      }
    ],
    "availability_zone": "edgecloud-site3",
    "bootable": "true",
    "description": "",
    "encrypted": false,
    "id": "48eb38f5-da62-42f3-a19e-f4fe58f92e5e",
    "metadata": {
      "attached_mode": "rw",
      "readonly": "False"
    },
    "multiattach": false,
    "name": "IEC-zhongshan01-test-edgestackEdge1-0002-volume-0000",
    "size": 40,
    "status": "in-use",
    "volume_type": "SATA"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
