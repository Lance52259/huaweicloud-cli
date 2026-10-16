# ListReplications

查询指定保护组下的所有复制对列表，如果不给定指定保护组则查询当前租户下的所有复制对列表。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/replications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    复制对所在的保护组的当前生产站点可用区。
  --limit
    optional    integer    query    每次请求返回结果个数限制，取值范围为[0,1000]的正整数，默认值为1000。
  --name
    optional    string    query    复制对的名称。支持模糊查询。
  --offset
    optional    integer    query    每次请求开始的下标，即偏移量，默认值为0。offset必须为数字，不能为负数。
  --protected_instance_id
    optional    string    query    保护实例的ID。
  --protected_instance_ids
    optional    string    query    保护实例的ID列表，格式为protected_instance_ids=['protected_instance_id1','protected_instance_id2',...,'protected_instance_idx']，请使用URL编码进行转换。返回“protected_instance_ids”中有效protected_instance_id的复制对列表，无效的protected_instance_id会被忽略。支持查询最多30个protected_instance_id对应的复制对列表。如果“protected_instance_id”和“protected_instance_ids”查询参数同时存在，“protected_instance_id”会被忽略。
  --query_type
    optional    string    query    查询场景类型。如需查询异常状态的复制对列表，query_type的值为“status_abnormal”。否则，query_type取值为空或“general”。
  --server_group_id
    optional    string    query    保护组的ID。
  --server_group_ids
    optional    string    query    保护组的ID列表，格式为server_group_ids=['server_group_id1','server_group_id2',...,'server_group_idx']，请使用URL编码进行转换。返回“server_group_ids”中有效server_group_id的复制对列表，无效的server_group_id会被忽略。支持查询最多30个server_group_id对应的复制对列表。如果“server_group_id”和“server_group_ids”查询参数同时存在，“server_group_id”会被忽略。
  --status
    optional    string    query    复制对的状态。
```

## 请求示例

1. 执行 `hcloud SDRS ListReplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListReplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "protected_instance_id": "value",
    "protected_instance_ids": "value",
    "query_type": "value",
    "server_group_id": "value",
    "server_group_ids": "value",
    "status": "value"
  }
}
```

```bash
hcloud SDRS ListReplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  replications.[N].id
    string    复制对的ID。
  replications.[N].name
    string    复制对的名称。
  replications.[N].description
    string    复制对的描述。
  replications.[N].status
    string    复制对的状态。
  replications.[N].volume_ids
    string    复制对使用的云硬盘ID。
  replications.[N].attachment.[N].protected_instance
    string    该复制对挂载的保护实例ID。
  replications.[N].attachment.[N].device
    string    挂载点。
  replications.[N].created_at
    string    创建时间。默认格式为："yyyy-MM-ddTHH:mm:ss.SSSZ"，例如："2019-04-01T12:00:00.000Z"
  replications.[N].updated_at
    string    更新时间。默认格式为："yyyy-MM-ddTHH:mm:ss.SSSZ"，例如："2019-04-01T12:00:00.000Z"
  replications.[N].replication_model
    string    复制对的复制类型。默认值为“hypermetro”，表示同步复制。
  replications.[N].progress
    integer    复制对的同步进度。单位：百分比（%）。
  replications.[N].failure_detail
    string    仅在复制对的状态“status”为“error”时，返回的错误码。
  replications.[N].record_metadata.multiattach
    boolean    复制对中的云硬盘是否为共享云硬盘。
  replications.[N].record_metadata.bootable
    boolean    复制对中的云硬盘是否为系统盘。
  replications.[N].record_metadata.volume_size
    integer    复制对中的云硬盘容量。单位：GB
  replications.[N].record_metadata.volume_type
    string    复制对中的云硬盘类型。SATA：普通IO磁盘类型。SAS：高IO磁盘类型。SSD：超高IO磁盘类型。co-p1：高IO（性能优化I型）uh-l1：超高IO（时延优化）其中co-p1和uh-l1两种云硬盘只能使用在HANA云服务器、HL1型云服务器、HL2型云服务器上。
  replications.[N].fault_level
    string    复制对的故障等级。0：表示无故障。2：表示当前生产站点的云硬盘无读写数据权限，此时建议执行故障切换操作。5：表示复制链路已断，不能执行故障切换操作，需联系技术支持工程师。
  replications.[N].server_group_id
    string    保护组的ID。
  replications.[N].priority_station
    string    标识复制对所在保护组的当前生产站点可用区。source：表示当前生产站点可用区为保护组source_availability_zone的值。target：表示当前生产站点可用区为保护组target_availability_zone的值。
  replications.[N].replication_status
    string    数据同步状态。active：表示数据已同步完成。inactive：表示数据未同步。copying：表示数据正在同步。active-stopped：表示数据已停止同步。
  count
    integer    列表中包含的复制对个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "replications": [
    {
      "attachment": [
        {
          "device": "/dev/vda",
          "protected_instance": "8a7a6339-679b-452b-948c-144e0ef85d9e"
        }
      ],
      "created_at": "2018-05-04T03:43:24.108526",
      "description": "description_test",
      "fault_level": "0",
      "id": "b93bc1c4-67ee-45a1-bc8a-d022fdd28811",
      "name": "test_replication_name",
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
