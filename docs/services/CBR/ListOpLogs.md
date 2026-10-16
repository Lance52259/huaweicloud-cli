# ListOpLogs

查询任务列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/operation-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    任务结束时间，格式为%YYYY-%mm-%ddT%HH:%MM:%SSZ，例如2018-02-01T12:00:00Z
  --enterprise_project_id
    optional    string    query    企业项目id或all_granted_eps，all_granted_eps表示查询用户有权限的所有企业项目id
  --limit
    optional    integer    query    每页显示的条目数量，正整数
  --offset
    optional    integer    query    偏移值，正整数
  --operation_type
    optional    string    query    任务类型
  --provider_id
    optional    string    query    备份提供商ID
  --resource_id
    optional    string    query    该任务操作的资源ID
  --resource_name
    optional    string    query    该任务操作的资源名称
  --start_time
    optional    string    query    任务开始时间，格式为%YYYY-%mm-%ddT%HH:%MM:%SSZ，例如2018-01-01T12:00:00Z
  --status
    optional    string    query    任务状态
  --vault_id
    optional    string    query    存储库ID,该任务操作的资源所属绑定的存储库。
  --vault_name
    optional    string    query    存储库名称，该任务操作资源所绑定的存储库名称。
```

## 请求示例

1. 执行 `hcloud CBR ListOpLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ListOpLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_type": "value",
    "provider_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "start_time": "value",
    "status": "value",
    "vault_id": "value",
    "vault_name": "value"
  }
}
```

```bash
hcloud CBR ListOpLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_logs.[N].checkpoint_id
    string    备份记录id
  operation_logs.[N].created_at
    string    创建时间,例如: "2020-02-23T01:00:32Z"
  operation_logs.[N].ended_at
    string    任务结束时间,例如: "2020-02-23T01:00:32Z"
  operation_logs.[N].error_info.code
    string    请参见[错误码](ErrorCode.xml)。
  operation_logs.[N].error_info.message
    string    错误信息
  operation_logs.[N].extra_info.backup.app_consistency_error_code
    string    应用一致性备份失败错误码。请参见[错误码](ErrorCode.xml)。
  operation_logs.[N].extra_info.backup.app_consistency_error_message
    string    应用一致性备份错误信息
  operation_logs.[N].extra_info.backup.app_consistency_status
    string    应用一致性备份状态；0:非应用一致性，1：应用一致性备份
  operation_logs.[N].extra_info.backup.backup_id
    string    备份副本ID
  operation_logs.[N].extra_info.backup.backup_name
    string    备份名称
  operation_logs.[N].extra_info.backup.incremental
    string    是否增备
  operation_logs.[N].extra_info.common.progress
    integer    进度，取值为0-100
  operation_logs.[N].extra_info.common.request_id
    string    请求id
  operation_logs.[N].extra_info.common.task_id
    string    备份任务id
  operation_logs.[N].extra_info.delete.backup_id
    string    备份副本ID
  operation_logs.[N].extra_info.delete.backup_name
    string    备份名称
  operation_logs.[N].extra_info.sync.sync_backup_num
    integer    同步备份副本数
  operation_logs.[N].extra_info.sync.delete_backup_num
    integer    删除的备份副本数
  operation_logs.[N].extra_info.sync.err_sync_backup_num
    integer    同步失败备副本数
  operation_logs.[N].extra_info.remove_resources.fail_count
    integer    删除失败的资源数量
  operation_logs.[N].extra_info.remove_resources.total_count
    integer    删除的备份数量
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  operation_logs.[N].extra_info.remove_resources.resources.[N].id
    string    待备份资源id
  operation_logs.[N].extra_info.remove_resources.resources.[N].name
    string    待备份资源名称，长度限制：0-255
  operation_logs.[N].extra_info.remove_resources.resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  operation_logs.[N].extra_info.replication.destination_backup_id
    string    目标副本ID
  operation_logs.[N].extra_info.replication.destination_checkpoint_id
    string    目标还原点ID
  operation_logs.[N].extra_info.replication.destination_project_id
    string    目标project_id
  operation_logs.[N].extra_info.replication.destination_region
    string    目标区域
  operation_logs.[N].extra_info.replication.source_backup_id
    string    源副本ID
  operation_logs.[N].extra_info.replication.source_checkpoint_id
    string    源还原点ID
  operation_logs.[N].extra_info.replication.source_project_id
    string    源project_id
  operation_logs.[N].extra_info.replication.source_region
    string    源区域
  operation_logs.[N].extra_info.replication.source_backup_name
    string    源备份名称
  operation_logs.[N].extra_info.replication.destination_backup_name
    string    目标备份名称
  operation_logs.[N].extra_info.resource.extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  operation_logs.[N].extra_info.resource.extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  operation_logs.[N].extra_info.resource.extra_info.include_volumes.[N].os_version
    string    操作系统类型
  operation_logs.[N].extra_info.resource.id
    string    待备份资源id
  operation_logs.[N].extra_info.resource.name
    string    待备份资源名称，长度限制：0-255
  operation_logs.[N].extra_info.resource.type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  operation_logs.[N].extra_info.restore.backup_id
    string    备份副本ID
  operation_logs.[N].extra_info.restore.backup_name
    string    备份名称
  operation_logs.[N].extra_info.restore.target_resource_id
    string    恢复目标资源ID
  operation_logs.[N].extra_info.restore.target_resource_name
    string    恢复目标资源名称
  operation_logs.[N].extra_info.vault_delete.fail_count
    integer    本次任务删除失败的资源数量
  operation_logs.[N].extra_info.vault_delete.total_count
    integer    本次任务删除的备份总数
  operation_logs.[N].extra_info.update_expiration_time.affected_backups_count
    integer    本次任务受影响的备份个数
  operation_logs.[N].extra_info.update_expiration_time.expiration_day
    string    本次任务预期过期日期，格式：YYYY-MM-DD。
  operation_logs.[N].id
    string    任务id
  operation_logs.[N].operation_type
    string    任务类型
  operation_logs.[N].policy_id
    string    策略ID
  operation_logs.[N].project_id
    string    项目ID
  operation_logs.[N].provider_id
    string    备份提供商ID。用于区分备份对象。
  operation_logs.[N].started_at
    string    任务开始时间,例如: "2020-02-23T01:00:32Z"
  operation_logs.[N].status
    string    任务状态
  operation_logs.[N].updated_at
    string    修改时间,例如: "2020-02-23T01:00:32Z"
  operation_logs.[N].vault_id
    string    任务操作资源所属存储库ID
  operation_logs.[N].vault_name
    string    任务操作资源所属存储库名称
  count
    integer    任务个数
  limit
    integer    每页显示的条目数量
  offset
    integer    偏移量，表示从此偏移量开始查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "operation_logs": [
    {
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
          "backup_name": "manualbk_backup"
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
