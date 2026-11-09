# ListBackups

查询所有备份

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --checkpoint_id
    optional    string    query    还原点ID
  --dec
    optional    boolean    query    专属云 （专属云场景使用，非专属云场景不生效）
  --end_time
    optional    string    query    备份产生时间范围的结束时间，格式为%YYYY-%mm-%ddT%HH:%MM:%SSZ，例如2018-02-01T12:00:00Z
  --enterprise_project_id
    optional    string    query    企业项目id或all_granted_eps，all_granted_eps表示查询用户有权限的所有企业项目id
  --existed_quantity_based_retention_backups
    optional    boolean    query    **参数解释：**
    是否查询按数量保留或永久保留自动备份
    **约束限制：**
    不涉及
    **取值范围：**
    - true：返回按数量保留或永久保留自动备份 
    - false：返回按时间保留自动备份
    **默认取值：**
    不涉及
  --image_type
    optional    string    query    备份类型
  --incremental
    optional    boolean    query    是否是增备
  --limit
    optional    integer    query    每页显示的条目数量，正整数
  --marker
    optional    string    query    上一次查询最后一条的id
  --member_status
    optional    string    query    共享状态
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    偏移值，正整数
  --own_type
    optional    string    query    持有类型，私有的private/共享的shared/全部all_granted，默认只查询private。
  --parent_id
    optional    string    query    父备份ID
  --resource_az
    optional    string    query    支持按az来过滤
  --resource_id
    optional    string    query    资源ID
  --resource_name
    optional    string    query    资源名称
  --resource_type
    optional    string    query    资源类型: 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 云桌面：OS::Workspace::DesktopV2
  --show_replication
    optional    boolean    query    是否返回复制记录
  --sort
    optional    string    query    sort的内容为一组由逗号分隔的属性及可选排序方向组成，形如<key1>[:<direction>],<key2>[:<direction>],其中direction的取值为asc (升序) 或 desc (降序),如没有传入direction参数，默认为降序，sort内容的长度限制为255个字符。key取值范围:[created_at，updated_at，name，status，protected_at，id]
  --start_time
    optional    string    query    备份产生时间范围的开始时间，格式为%YYYY-%mm-%ddT%HH:%MM:%SSZ，例如2018-02-01T12:00:00Z
  --status
    optional    string    query    状态。
    调用API时，支持通过传多个status值进行过滤。例如：status=available&status=error
  --used_percent
    optional    string    query    根据存储库使用率过滤备份，取值范围 [1, 100]，含1和100。例如，used_percent=80，表示筛选所属存储库使用率大于等于80%的所有备份。
  --vault_id
    optional    string    query    存储库ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ListBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ListBackups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "checkpoint_id": "value",
    "dec": true,
    "end_time": "value",
    "enterprise_project_id": "value",
    "existed_quantity_based_retention_backups": true,
    "image_type": "value",
    "incremental": true,
    "limit": 1,
    "marker": "value",
    "member_status": "value",
    "name": "value",
    "offset": 1,
    "own_type": "value",
    "parent_id": "value",
    "resource_az": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "show_replication": true,
    "sort": "value",
    "start_time": "value",
    "status": "value",
    "used_percent": "value",
    "vault_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backups.[N].checkpoint_id
    string    还原点ID
  backups.[N].created_at
    string    创建时间，例如:"2020-02-05T10:38:34.209782"
  backups.[N].description
    string    备份描述
  backups.[N].expired_at
    string    过期时间，例如:"2020-02-05T10:38:34.209782"
  backups.[N].extend_info.auto_trigger
    boolean    是否是自动生成的备份副本
  backups.[N].extend_info.bootable
    boolean    是否系统盘备份
  backups.[N].extend_info.snapshot_id
    string    卷备份副本的快照id
  backups.[N].extend_info.support_lld
    boolean    是否支持lazyloading快速恢复
  backups.[N].extend_info.supported_restore_mode
    string    备份支持恢复的方式，当前取值包含na,snapshot和backup。如果该字段取值为snapshot，代表备份此时已经支持创建整机镜像；如果该字段取值为backup，备份支持通过云服务器上硬盘的备份进行恢复；如果该字段取值为na，备份不支持恢复。
  backups.[N].extend_info.os_images_data.[N].image_id
    string    镜像ID
  backups.[N].extend_info.contain_system_disk
    boolean    整机备份是否包含系统盘
  backups.[N].extend_info.encrypted
    boolean    是否加密
  backups.[N].extend_info.system_disk
    boolean    是否是系统盘
  backups.[N].extend_info.is_multi_az
    boolean    备份类型是否为多AZ
  backups.[N].id
    string    备份ID
  backups.[N].image_type
    string    [备份类型。取值为backup和replication。](tag:hws,hws_hk,ocb)
    [备份类型。取值为backup。](tag:g42,hk_g42,sbc,dt,fcs_vm,ctc,tm,tlf,cmcc,hcso_dt)
  backups.[N].name
    string    备份名称
  backups.[N].parent_id
    string    父备份ID
  backups.[N].project_id
    string    项目ID
  backups.[N].protected_at
    string    备份时间
  backups.[N].resource_az
    string    资源可用区
  backups.[N].resource_id
    string    资源ID
  backups.[N].resource_name
    string    资源名称
  backups.[N].resource_size
    integer    资源大小，单位为GB
  backups.[N].resource_type
    string    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Ironic::BareMetalServer, OS::Native::Server, OS::Sfs::Turbo, OS::Workspace::DesktopV2](tag:hws,hws_hk)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Sfs::Turbo](tag:hk_g42,sbc,dt)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Ironic::BareMetalServer, OS::Sfs::Turbo](tag:fcs_vm,ctc,ocb,tm)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume](tag:tlf,cmcc,hcso_dt)
    [资源类型: OS::Nova::Server, OS::Cinder::Volume, OS::Sfs::Turbo, OS::Workspace::DesktopV2](tag:g42)
  backups.[N].scheduled_operation_id
    string    策略ID，取值范围不涉及。
  backups.[N].status
    string    备份状态
    - available: 可用
    - protecting: 保护中
    - deleting: 删除中
    - restoring: 恢复中
    - error: 异常
    - waiting_protect: 等待保护
    - waiting_delete: 等待删除
    - waiting_restore: 等待恢复
  backups.[N].updated_at
    string    更新时间，例如:"2020-02-05T10:38:34.209782"
  backups.[N].vault_id
    string    存储库ID
  backups.[N].replication_records.[N].created_at
    string    复制的开始时间
  backups.[N].replication_records.[N].destination_backup_id
    string    复制的目的备份ID
  backups.[N].replication_records.[N].destination_checkpoint_id
    string    复制的目的备份记录ID
  backups.[N].replication_records.[N].destination_project_id
    string    复制的目标项目ID
  backups.[N].replication_records.[N].destination_region
    string    复制的目标区域
  backups.[N].replication_records.[N].destination_vault_id
    string    目标存储库ID
  backups.[N].replication_records.[N].extra_info.progress
    integer    复制进度
  backups.[N].replication_records.[N].extra_info.fail_code
    string    失败错误码，成功时为空
  backups.[N].replication_records.[N].extra_info.fail_reason
    string    错误原因
  backups.[N].replication_records.[N].extra_info.auto_trigger
    boolean    是否为自动调度复制
  backups.[N].replication_records.[N].extra_info.destination_vault_id
    string    目标端的存储库id
  backups.[N].replication_records.[N].id
    string    复制记录ID
  backups.[N].replication_records.[N].source_backup_id
    string    复制的源备份ID
  backups.[N].replication_records.[N].source_checkpoint_id
    string    复制的源备份记录ID
  backups.[N].replication_records.[N].source_project_id
    string    复制的源项目ID
  backups.[N].replication_records.[N].source_region
    string    复制的源区域
  backups.[N].replication_records.[N].status
    string    复制的状态
  backups.[N].replication_records.[N].vault_id
    string    备份所在的存储库ID
  backups.[N].enterprise_project_id
    string    企业项目id,默认为‘0’。
  backups.[N].provider_id
    string    备份提供商ID，用于区分备份对象。当前取值包含：
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881， 该值代表备份对象为SFS Turbo。a13639de-00be-4e94-af30-26912d75e4a2，该值代表备份对象为混合云VMware备份。](tag:hws,hws_hk)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881，该值代表备份对象为SFS Turbo。](tag:ocb,tlf,sbc,fcs_vm,g42,tm,dt,cmcc)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。3f3c3220-245c-4805-b811-758870015881，该值代表备份对象为SFS Turbo。86a80900-71bf-4961-956a-d52df944f84a，该值代表备份对象为Workspace。](tag:ctc)
    [0daac4c5-6707-4851-97ba-169e36266b66，该值代表备份对象为云服务器。d1603440-187d-4516-af25-121250c7cc97，该值代表备份对象为云硬盘。](tag:hcso_dt)
  backups.[N].incremental
    boolean    是否是增备
  backups.[N].version
    integer    备份副本快照类型
  count
    integer    备份个数
  offset
    integer    偏移量，表示从此偏移量开始查询
  limit
    integer    每页显示的条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "checkpoint_id": "1fced58b-2a31-4851-bcbb-96216f83ce99",
      "children": [],
      "created_at": "2020-02-21T07:00:54.065135",
      "description": "",
      "expired_at": "2020-05-21T07:00:54.060493",
      "extend_info": {
        "architecture": "x86_64",
        "auto_trigger": true,
        "bootable": null,
        "contain_system_disk": true,
        "os_images_data": null,
        "progress": null,
        "snapshot_id": null,
        "support_lld": true,
        "supported_restore_mode": "backup",
        "system_disk": false
      },
      "id": "b1c4afd9-e7a6-4888-9010-c2bac3aa7910",
      "image_type": "backup",
      "name": "autobk_b629",
      "parent_id": null,
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "protected_at": null,
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resource_az": "br-iaas-odin1a",
      "resource_id": "1a503932-ee8f-4dd5-8248-8dfb57e584c5",
      "resource_name": "test001-02",
      "resource_size": 40,
      "resource_type": "OS::Nova::Server",
      "status": "available",
      "updated_at": "2020-02-21T07:07:25.113761",
      "vault_id": "cca85ea5-00a4-418d-9222-bd83985bc515"
    },
    {
      "checkpoint_id": "f64c351f-769f-4c04-8806-fd90a59e9b12",
      "children": [],
      "created_at": "2020-02-21T07:00:34.882174",
      "description": "",
      "expired_at": "2020-03-22T07:00:34.877896",
      "extend_info": {
        "auto_trigger": true,
        "bootable": true,
        "encrypted": false,
        "os_images_data": null,
        "progress": 100,
        "snapshot_id": "e3def9a8-e4b4-4c12-b132-f4ba8ce9a34f",
        "support_lld": true,
        "supported_restore_mode": null,
        "system_disk": false
      },
      "id": "5606aab5-2dc2-4498-8144-dc848d099af5",
      "image_type": "backup",
      "name": "autobk_6809",
      "parent_id": null,
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "protected_at": null,
      "provider_id": "d1603440-187d-4516-af25-121250c7cc97",
      "resource_az": "br-iaas-odin1a",
      "resource_id": "54f7ccbc-072f-4ec5-a7b7-b24dabdb4539",
      "resource_name": "qsy_000",
      "resource_size": 40,
      "resource_type": "OS::Cinder::Volume",
      "status": "available",
      "updated_at": "2020-02-21T07:09:37.767084",
      "vault_id": "79bd9daa-884f-4f84-b8fe-235d58cd927d"
    }
  ],
  "count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
