# UpdateBackup

根据备份ID更改备份。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/backups/{{backup_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份ID
  --backup.name
    optional    string    body    备份名称
```

## 请求示例

```bash
hcloud CBR UpdateBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup.checkpoint_id
    string    还原点ID
  backup.created_at
    string    创建时间，例如:"2020-02-05T10:38:34.209782"
  backup.description
    string    备份描述
  backup.expired_at
    string    过期时间，例如:"2020-02-05T10:38:34.209782"
  backup.extend_info.auto_trigger
    boolean    是否是自动生成的备份副本
  backup.extend_info.bootable
    boolean    是否系统盘备份
  backup.extend_info.snapshot_id
    string    卷备份副本的快照id
  backup.extend_info.support_lld
    boolean    是否支持lazyloading快速恢复
  backup.extend_info.supported_restore_mode
    string    备份支持恢复的方式，当前取值包含na,snapshot和backup。如果该字段取值为snapshot，代表备份此时已经支持创建整机镜像；如果该字段取值为backup，备份支持通过云服务器上硬盘的备份进行恢复；如果该字段取值为na，备份不支持恢复。
  backup.extend_info.os_images_data.[N].image_id
    string    镜像ID
  backup.extend_info.contain_system_disk
    boolean    整机备份是否包含系统盘
  backup.extend_info.encrypted
    boolean    是否加密
  backup.extend_info.system_disk
    boolean    是否是系统盘
  backup.extend_info.is_multi_az
    boolean    备份类型是否为多AZ
  backup.id
    string    备份ID
  backup.image_type
    string    [备份类型。取值为backup和replication。](tag:hws,hws_hk,ocb)
    [备份类型。取值为backup。](tag:g42,hk_g42,sbc,dt,fcs_vm,ctc,tm,tlf,cmcc,hcso_dt)
  backup.name
    string    备份名称
  backup.parent_id
    string    父备份ID
  backup.project_id
    string    项目ID
  backup.protected_at
    string    备份时间
  backup.resource_az
    string    资源可用区
  backup.resource_id
    string    资源ID
  backup.resource_name
    string    资源名称
  backup.resource_size
    integer    资源大小，单位为GB
  backup.resource_type
    string    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Ironic::BareMetalServer, OS::Native::Server, OS::Sfs::Turbo, OS::Workspace::DesktopV2](tag:hws,hws_hk)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Sfs::Turbo](tag:hk_g42,sbc,dt)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Ironic::BareMetalServer, OS::Sfs::Turbo](tag:fcs_vm,ctc,ocb,tm)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume](tag:tlf,cmcc,hcso_dt)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Sfs::Turbo, OS::Workspace::DesktopV2](tag:g42)
  backup.scheduled_operation_id
    string    策略ID，取值范围不涉及。
  backup.status
    string    备份状态
    - available: 可用
    - protecting: 保护中
    - deleting: 删除中
    - restoring: 恢复中
    - error: 异常
    - waiting_protect: 等待保护
    - waiting_delete: 等待删除
    - waiting_restore: 等待恢复
  backup.updated_at
    string    更新时间，例如:"2020-02-05T10:38:34.209782"
  backup.vault_id
    string    存储库ID
  backup.replication_records.[N].created_at
    string    复制的开始时间
  backup.replication_records.[N].destination_backup_id
    string    复制的目的备份ID
  backup.replication_records.[N].destination_checkpoint_id
    string    复制的目的备份记录ID
  backup.replication_records.[N].destination_project_id
    string    复制的目标项目ID
  backup.replication_records.[N].destination_region
    string    复制的目标区域
  backup.replication_records.[N].destination_vault_id
    string    目标存储库ID
  backup.replication_records.[N].extra_info.progress
    integer    复制进度
  backup.replication_records.[N].extra_info.fail_code
    string    失败错误码，成功时为空
  backup.replication_records.[N].extra_info.fail_reason
    string    错误原因
  backup.replication_records.[N].extra_info.auto_trigger
    boolean    是否为自动调度复制
  backup.replication_records.[N].extra_info.destination_vault_id
    string    目标端的存储库id
  backup.replication_records.[N].id
    string    复制记录ID
  backup.replication_records.[N].source_backup_id
    string    复制的源备份ID
  backup.replication_records.[N].source_checkpoint_id
    string    复制的源备份记录ID
  backup.replication_records.[N].source_project_id
    string    复制的源项目ID
  backup.replication_records.[N].source_region
    string    复制的源区域
  backup.replication_records.[N].status
    string    复制的状态
  backup.replication_records.[N].vault_id
    string    备份所在的存储库ID
  backup.enterprise_project_id
    string    企业项目id,默认为‘0’。
  backup.provider_id
    string    备份提供商ID，用于区分备份对象。当前取值包含：
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881， 该值代表备份对象为SFS Turbo。a13639de-00be-4e94-af30-26912d75e4a2，该值代表备份对象为混合云VMware备份。](tag:hws,hws_hk)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881，该值代表备份对象为SFS Turbo。](tag:ocb,tlf,sbc,fcs_vm,g42,tm,dt,cmcc)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881，该值代表备份对象为SFS Turbo。86a80900-71bf-4961-956a-d52df944f84a，该值代表备份对象为Workspace。](tag:ctc)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。](tag:hcso_dt)
  backup.incremental
    boolean    是否是增备
  backup.version
    integer    备份副本快照类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup": {
    "checkpoint_id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "children": [
      {
        "checkpoint_id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
        "children": [],
        "created_at": "2019-05-10T07:59:59.450700",
        "description": null,
        "expired_at": null,
        "extend_info": {
          "app_consistency": null,
          "auto_trigger": true,
          "bootable": true,
          "encrypted": true,
          "os_images_data": null,
          "progress": null,
          "snapshot_id": "5230a977-1a94-4092-8edd-519303a44cda",
          "support_lld": null,
          "supported_restore_mode": null
        },
        "id": "5d822633-2bbf-4af8-a16e-5ab1c7705235",
        "image_type": "backup",
        "name": "autobk_a843_ecs-1f0f-0002",
        "parent_id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
        "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
        "protected_at": null,
        "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
        "replication_records": [],
        "resource_az": null,
        "resource_id": "eccbcfdd-f843-4bbb-b2c0-a5ce861f9376",
        "resource_name": "ecs-1f0f-0002",
        "resource_size": 40,
        "resource_type": "OS::Cinder::Volume",
        "status": "available",
        "updated_at": null,
        "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
      }
    ],
    "created_at": "2019-05-10T07:59:12.084695",
    "description": "backup_description",
    "enterprise_project_id": "0",
    "expired_at": null,
    "extend_info": {
      "app_consistency": {
        "app_consistency": "0",
        "app_consistency_error_code": "0",
        "app_consistency_error_message": "",
        "app_consistency_status": "0"
      },
      "auto_trigger": true,
      "bootable": null,
      "contain_system_disk": true,
      "os_images_data": null,
      "progress": null,
      "snapshot_id": null,
      "support_lld": true,
      "supported_restore_mode": "backup"
    },
    "id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
    "image_type": "backup",
    "name": "backup-name02",
    "parent_id": null,
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "protected_at": null,
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "replication_records": [],
    "resource_az": "az1.dc1",
    "resource_id": "94eba8b2-acc9-4d82-badc-127144cc5526",
    "resource_name": "ecs-1f0f-0002",
    "resource_size": 40,
    "resource_type": "OS::Nova::Server",
    "status": "available",
    "updated_at": null,
    "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
