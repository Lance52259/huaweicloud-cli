# UpdateProtectionGroupName

更新某一个保护组的名称。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/server-groups/{{server_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    保护组ID。
  --server_group.name
    required    string    body    保护组的名称。
    最大支持长度为64个字节。
    只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
```

## 请求示例

```bash
hcloud SDRS UpdateProtectionGroupName --cli-profile=profileName --project_id=value --server_group_id=value --server_group.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_group.id
    string    保护组的ID。
  server_group.name
    string    保护组的名称。
  server_group.description
    string    保护组的描述。
  server_group.status
    string    保护组的状态。
  server_group.progress
    integer    保护组的同步进度。单位：百分比（%）。
  server_group.source_availability_zone
    string    保护组创建时的生产站点可用区名称。注意：保护组切换、故障切换后，该值不变。
  server_group.target_availability_zone
    string    保护组创建时的容灾站点可用区名称。注意：保护组切换、故障切换后，该值不变。
  server_group.domain_id
    string    双活域ID。
  server_group.domain_name
    string    双活域名称。
  server_group.priority_station
    string    用于标识保护组的当前生产站点。
    source：表示当前生产站点可用区为source_availability_zone的值。
    target：表示当前生产站点可用区为target_availability_zone的值。
  server_group.protected_instance_num
    integer    该保护组中保护实例的个数。
  server_group.replication_num
    integer    该保护组中复制对的个数。
  server_group.disaster_recovery_drill_num
    integer    该保护组中容灾演练的个数。
  server_group.protected_status
    string    保护状态。started：表示该保护组开始保护。stopped：表示该保护组停止保护。
    说明:系统近期进行了升级，对于升级后创建的保护组，该字段值为null，无实际意义。
  server_group.replication_status
    string    数据同步状态。
    active：表示数据已同步完成。
    inactive：表示数据未同步。
    copying：表示数据正在同步。
    active-stopped：表示数据已停止同步。
     说明:系统近期进行了升级，对于升级后创建的保护组，该字段值为null，无实际意义。
  server_group.health_status
    string    健康状态。
    normal：表示该保护组处于正常状态。
    abnormal：表示该保护组处于非正常状态。 
    说明:系统近期进行了升级，对于升级后创建的保护组，该字段值为null，无实际意义。
  server_group.source_vpc_id
    string    生产站点虚拟私有云ID。
  server_group.target_vpc_id
    string    容灾站点虚拟私有云ID。
  server_group.test_vpc_id
    string    容灾演练虚拟私有云ID。（该参数暂未使用）
  server_group.dr_type
    string    部署模式。默认值为“migration”，migration表示VPC内迁移。
  server_group.created_at
    string    创建时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  server_group.updated_at
    string    更新时间。默认格式为："yyyy-MM-dd'T'HH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  server_group.protection_type
    string    保护模式。
    replication-pair：表示以复制对为单位进行数据同步。
    null：表示将保护组中的所有复制对作为一个整体进行数据同步。
     说明:当保护组中的所有复制对作为一个整体进行数据同步时，如果数据同步失败，保护组中的所有复制对都会受到影响。因此，SDRS服务对系统做了优化升级：
    对于升级后创建的资源，默认以复制对为单位进行数据同步，返回值为replication-pair；
    对于已有资源，仍以一个整体进行数据同步，返回值为null。
  server_group.replication_model
    string    复制类型。
    说明:预留参数，暂未启用。
  server_group.server_type
    string    管理的服务器类型
    ECS：表示管理的服务器类型为云服务器。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_group": {
    "created_at": "2019-05-22 08:16:54.413",
    "description": null,
    "disaster_recovery_drill_num": 0,
    "domain_id": "fb4bb8e3-a574-4437-a156-78c916aeea4d",
    "domain_name": "ActiveactiveDomain",
    "dr_type": "migration",
    "health_status": null,
    "id": "decf224d-87fe-403a-8721-037a1a45c287",
    "name": "Protection-Group-lwx",
    "priority_station": "source",
    "progress": 0,
    "protected_instance_num": 0,
    "protected_status": null,
    "protection_type": "replication-pair",
    "replication_model": null,
    "replication_num": 0,
    "replication_status": null,
    "source_availability_zone": "cn-north-1a",
    "source_vpc_id": "046852ef-c49d-409b-8389-546aaaa5701f",
    "status": "available",
    "target_availability_zone": "cn-north-1b",
    "target_vpc_id": "046852ef-c49d-409b-8389-546aaaa5701f",
    "test_vpc_id": null,
    "updated_at": "2019-05-23 09:11:10.856"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
