# UpdateReplicationName

更新复制对名称。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/replications/{{replication_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --replication_id
    required    string    path    replication_id
  --replication.name
    required    string    body    复制对的名称。最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
```

## 请求示例

```bash
hcloud SDRS UpdateReplicationName --cli-profile=profileName --project_id=value --replication_id=value --replication.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  replication.id
    string    复制对的ID。
  replication.name
    string    复制对的名称。
  replication.description
    string    复制对的描述。
  replication.status
    string    复制对的状态。
  replication.volume_ids
    string    复制对使用的云硬盘ID。
  replication.attachment.[N].protected_instance
    string    该复制对挂载的保护实例ID。
  replication.attachment.[N].device
    string    挂载点。
  replication.created_at
    string    创建时间。默认格式为："yyyy-MM-ddTHH:mm:ss.SSSZ"，例如："2019-04-01T12:00:00.000Z"
  replication.updated_at
    string    更新时间。默认格式为："yyyy-MM-ddTHH:mm:ss.SSSZ"，例如："2019-04-01T12:00:00.000Z"
  replication.replication_model
    string    复制对的复制类型。默认值为“hypermetro”，表示同步复制。
  replication.progress
    integer    复制对的同步进度。单位：百分比（%）。
  replication.failure_detail
    string    仅在复制对的状态“status”为“error”时，返回的错误码。
  replication.record_metadata.multiattach
    boolean    复制对中的云硬盘是否为共享云硬盘。
  replication.record_metadata.bootable
    boolean    复制对中的云硬盘是否为系统盘。
  replication.record_metadata.volume_size
    integer    复制对中的云硬盘容量。单位：GB
  replication.record_metadata.volume_type
    string    复制对中的云硬盘类型。SATA：普通IO磁盘类型。SAS：高IO磁盘类型。SSD：超高IO磁盘类型。co-p1：高IO（性能优化I型）uh-l1：超高IO（时延优化）其中co-p1和uh-l1两种云硬盘只能使用在HANA云服务器、HL1型云服务器、HL2型云服务器上。
  replication.fault_level
    string    复制对的故障等级。0：表示无故障。2：表示当前生产站点的云硬盘无读写数据权限，此时建议执行故障切换操作。5：表示复制链路已断，不能执行故障切换操作，需联系技术支持工程师。
  replication.server_group_id
    string    保护组的ID。
  replication.priority_station
    string    标识复制对所在保护组的当前生产站点可用区。source：表示当前生产站点可用区为保护组source_availability_zone的值。target：表示当前生产站点可用区为保护组target_availability_zone的值。
  replication.replication_status
    string    数据同步状态。active：表示数据已同步完成。inactive：表示数据未同步。copying：表示数据正在同步。active-stopped：表示数据已停止同步。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "replication": {
    "attachment": [
      {
        "device": "/dev/vda",
        "protected_instance": "8a7a6339-679b-452b-948c-144e0ef85d9c"
      }
    ],
    "created_at": "2018-05-04T03:43:24.108526",
    "description": "test_description",
    "fault_level": "0",
    "id": "b93bc1c4-67ee-45a1-bc8a-d022fdd28811",
    "name": "test_sdrs_replication",
    "priority_station": "source",
    "progress": 0,
    "record_metadata": {
      "bootable": false,
      "multiattach": false,
      "volume_size": 10,
      "volume_type": "SATA"
    },
    "replication_model": "hypermetro",
    "server_group_id": "c2aee29a-2959-4d01-9755-01cc76a4d17d",
    "status": "available",
    "updated_at": "2018-05-04T03:44:28.322873",
    "volume_ids": "48dda0c0-c800-46f2-9728-a519ff783d35,388b324a-a9d1-44a4-a00d-42085f22a9bc"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
