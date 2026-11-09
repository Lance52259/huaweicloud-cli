# ShowOpLog

根据指定任务ID查询任务

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/operation-logs/{{operation_log_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --operation_log_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud CBR ShowOpLog --cli-profile=profileName --project_id=value --operation_log_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_log.checkpoint_id
    string    备份记录id
  operation_log.created_at
    string    创建时间,例如: "2020-02-23T01:00:32Z"
  operation_log.ended_at
    string    任务结束时间,例如: "2020-02-23T01:00:32Z"
  operation_log.error_info.code
    string    请参见[错误码](ErrorCode.xml)。
  operation_log.error_info.message
    string    错误信息
  operation_log.extra_info.backup.app_consistency_error_code
    string    应用一致性备份失败错误码。请参见[错误码](ErrorCode.xml)。
  operation_log.extra_info.backup.app_consistency_error_message
    string    应用一致性备份错误信息
  operation_log.extra_info.backup.app_consistency_status
    string    应用一致性备份状态；0:非应用一致性，1：应用一致性备份
  operation_log.extra_info.backup.backup_id
    string    备份副本ID
  operation_log.extra_info.backup.backup_name
    string    备份名称
  operation_log.extra_info.backup.incremental
    string    是否增备
  operation_log.extra_info.common.progress
    integer    进度，取值为0-100
  operation_log.extra_info.common.request_id
    string    请求id
  operation_log.extra_info.common.task_id
    string    备份任务id
  operation_log.extra_info.delete.backup_id
    string    备份副本ID
  operation_log.extra_info.delete.backup_name
    string    备份名称
  operation_log.extra_info.sync.sync_backup_num
    integer    同步备份副本数
  operation_log.extra_info.sync.delete_backup_num
    integer    删除的备份副本数
  operation_log.extra_info.sync.err_sync_backup_num
    integer    同步失败备副本数
  operation_log.extra_info.remove_resources.fail_count
    integer    删除失败的资源数量
  operation_log.extra_info.remove_resources.total_count
    integer    删除的备份数量
  operation_log.extra_info.remove_resources.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    **参数解释：**
    需要排除备份的卷ID列表，列表元素为String类型的UUID。
    **取值范围：**
    不涉及
  operation_log.extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].id
    string    **参数解释：**
    备份时，需要备份的卷的ID
    **取值范围：**
    格式为uuid
  operation_log.extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].os_version
    string    **参数解释：**
    操作系统类型
    **取值范围：**
    不涉及
  operation_log.extra_info.remove_resources.resources.[N].id
    string    **参数解释：**
    待备份资源ID，用于标识需要备份的资源。
    [获取方法请参见"[查询存储库绑定资源信息](https://support.huaweicloud.com/api-cbr/ShowVault.html)"，"[查询资源可保护性](https://support.huaweicloud.com/api-cbr/ShowProtectable.html)"。](tag:hws)
    [获取方法请参见"[查询存储库绑定资源信息](https://support.huaweicloud.com/intl/zh-cn/api-cbr/ShowVault.html)"，"[查询资源可保护性](https://support.huaweicloud.com/intl/zh-cn/api-cbr/ShowProtectable.html)"。](tag:hws_hk)
    **取值范围：**
    格式为UUID
  operation_log.extra_info.remove_resources.resources.[N].name
    string    **参数解释：**
    待备份资源名称，用于标识待备份的资源名称。
    **取值范围：**
    长度为0~255个字符。
  operation_log.extra_info.remove_resources.resources.[N].type
    string    **参数解释：**
    待备份资源的类型，用于指定待备份的资源类型，不同类型对应不同的云服务资源。
    **取值范围：**
    [OS::Nova::Server：云服务器； OS::Cinder::Volume：云硬盘；OS::Ironic::BareMetalServer：裸金属服务器；OS::Sfs::Turbo：SFS Turbo文件系统；OS::Workspace::DesktopV2：云桌面。](tag:hws,hws_hk)
    [OS::Nova::Server：云服务器；OS::Cinder::Volume：云硬盘；OS::Sfs::Turbo：SFS Turbo文件系统。](tag:hk_g42,sbc,dt)
    [OS::Nova::Server：云服务器；OS::Cinder::Volume：云硬盘；OS::Ironic::BareMetalServer：裸金属服务器；OS::Sfs::Turbo：SFS Turbo文件系统。](tag:fcs_vm,ctc,ocb,tm)
    [OS::Nova::Server：云服务器；OS::Cinder::Volume：云硬盘。](tag:tlf,cmcc,hcso_dt)
    [OS::Nova::Server：云服务器；OS::Cinder::Volume：云硬盘；OS::Sfs::Turbo：SFS Turbo文件系统；OS::Workspace::DesktopV2：云桌面。](tag:g42)
  operation_log.extra_info.replication.destination_backup_id
    string    目标副本ID
  operation_log.extra_info.replication.destination_checkpoint_id
    string    目标还原点ID
  operation_log.extra_info.replication.destination_project_id
    string    目标project_id
  operation_log.extra_info.replication.destination_region
    string    目标区域
  operation_log.extra_info.replication.source_backup_id
    string    源副本ID
  operation_log.extra_info.replication.source_checkpoint_id
    string    源还原点ID
  operation_log.extra_info.replication.source_project_id
    string    源project_id
  operation_log.extra_info.replication.source_region
    string    源区域
  operation_log.extra_info.replication.source_backup_name
    string    源备份名称
  operation_log.extra_info.replication.destination_backup_name
    string    目标备份名称
  operation_log.extra_info.resource.extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  operation_log.extra_info.resource.extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  operation_log.extra_info.resource.extra_info.include_volumes.[N].os_version
    string    操作系统类型
  operation_log.extra_info.resource.id
    string    待备份资源id
  operation_log.extra_info.resource.name
    string    待备份资源名称，长度限制：0-255
  operation_log.extra_info.resource.type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  operation_log.extra_info.restore.backup_id
    string    备份副本ID
  operation_log.extra_info.restore.backup_name
    string    备份名称
  operation_log.extra_info.restore.target_resource_id
    string    恢复目标资源ID
  operation_log.extra_info.restore.target_resource_name
    string    恢复目标资源名称
  operation_log.extra_info.vault_delete.fail_count
    integer    本次任务删除失败的资源数量
  operation_log.extra_info.vault_delete.total_count
    integer    本次任务删除的备份总数
  operation_log.extra_info.update_expiration_time.affected_backups_count
    integer    本次任务受影响的备份个数
  operation_log.extra_info.update_expiration_time.expiration_day
    string    本次任务预期过期日期，格式：YYYY-MM-DD。
  operation_log.id
    string    任务id
  operation_log.operation_type
    string    任务类型
  operation_log.policy_id
    string    策略ID
  operation_log.project_id
    string    项目ID
  operation_log.provider_id
    string    备份提供商ID。用于区分备份对象。
  operation_log.started_at
    string    任务开始时间,例如: "2020-02-23T01:00:32Z"
  operation_log.status
    string    任务状态
  operation_log.updated_at
    string    修改时间,例如: "2020-02-23T01:00:32Z"
  operation_log.vault_id
    string    任务操作资源所属存储库ID
  operation_log.vault_name
    string    任务操作资源所属存储库名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_log": {
    "checkpoint_id": "b432511f-d889-428f-8b0e-5f47c524c6b6",
    "created_at": "2019-05-23T14:31:36.039365",
    "ended_at": "2019-05-23T14:35:23.511155",
    "error_info": {
      "code": "",
      "message": ""
    },
    "extra_info": {
      "backup": {
        "backup_id": "0e5d0ef6-7f0a-4890-b98c-cb12490e31c1",
        "backup_name": "manualbk_1234"
      },
      "common": {
        "progress": 100,
        "request_id": "req-cdb98cc4-e87b-4f40-9b4a-57ec036620bc"
      },
      "resource": {
        "id": "1dab32fa-ebf2-415a-ab0b-eabe6353bc86",
        "name": "ECS-0001",
        "type": "OS::Nova::Server"
      }
    },
    "id": "4827f2da-b008-4507-ab7d-42d0df5ed912",
    "operation_type": "backup",
    "policy_id": null,
    "project_id": "04f1829c788037ac2fb8c01eb2b04b95",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "started_at": "2019-05-23T14:31:36.007230",
    "status": "success",
    "updated_at": "2019-05-23T14:35:23.584418",
    "vault_id": null,
    "vault_name": null
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BackupService.6500",
  "error_msg": "Operation log does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
