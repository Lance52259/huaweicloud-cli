# ListProtectable

查询可保护性资源列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/protectables/{{protectable_type}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protectable_type
    required    string    path    对象类型
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目ID，获取企业项目ID请参考[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)(tag:hws)[查询企业项目列表](https://support.huaweicloud.com/intl/zh-cn/api-em/zh-cn_topic_0121230880.html)(tag:hws_hk)[《企业管理API参考》“查询企业项目列表”章节](tag:ctc,dt,tm,sbc,hws_eu,fcs_vm,hcso_dt,srg)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --id
    optional    string    query    根据资源id过滤
  --limit
    optional    integer    query    每页显示的条目数量，每页最多支持50条
  --marker
    optional    string    query    上一次查询最后一条的ID
  --name
    optional    string    query    按名称过滤
  --offset
    optional    integer    query    偏移值
  --server_id
    optional    string    query    根据该id过滤属于该服务器的所有磁盘，支持企业多项目的用户才能传入此参数
  --status
    optional    string    query    资源的状态，如available，error 等
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ListProtectable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ListProtectable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "protectable_type": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "server_id": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR ListProtectable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].children.[N]
    array<object>    子资源
  instances.[N].detail
    object    资源详情
  instances.[N].id
    string    id
  instances.[N].name
    string    名称
  instances.[N].protectable.code
    string    不支持备份的错误码
  instances.[N].protectable.reason
    string    不支持备份的原因
  instances.[N].protectable.result
    boolean    是否可备份
  instances.[N].protectable.vault.billing.allocated
    integer    已分配容量，单位GB
  instances.[N].protectable.vault.billing.charging_mode
    string    创建模式
  instances.[N].protectable.vault.billing.cloud_type
    string    云平台
  instances.[N].protectable.vault.billing.consistent_level
    string    崩溃一致性（crash_consistent）或应用一致性（app_consistent）
  instances.[N].protectable.vault.billing.object_type
    string    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  instances.[N].protectable.vault.billing.order_id
    string    订单ID
  instances.[N].protectable.vault.billing.product_id
    string    产品ID
  instances.[N].protectable.vault.billing.protect_type
    string    保护类型
  instances.[N].protectable.vault.billing.size
    integer    容量，单位GB
  instances.[N].protectable.vault.billing.spec_code
    string    规格编码: 云服务备份存储库:vault.backup.server.normal;云硬盘备份存储库:vault.backup.volume.normal;文件备份存储库:vault.backup.turbo.normal;数据库备份存储库:vault.backup.database.normal;混合云备份存储库:vault.hybrid.server.normal;复制备份存储库:vault.replication.server.normal
  instances.[N].protectable.vault.billing.status
    string    存储库状态
  instances.[N].protectable.vault.billing.storage_unit
    string    存储库桶名
  instances.[N].protectable.vault.billing.used
    integer    已使用容量，单位MB
  instances.[N].protectable.vault.billing.frozen_scene
    string    冻结场景
  instances.[N].protectable.vault.billing.is_multi_az
    boolean    存储库多az属性
  instances.[N].protectable.vault.description
    string    存储库自定义描述信息。
  instances.[N].protectable.vault.id
    string    存储库ID
  instances.[N].protectable.vault.name
    string    存储库名称
  instances.[N].protectable.vault.project_id
    string    项目ID
  instances.[N].protectable.vault.provider_id
    string    存储库资源类型id
  instances.[N].protectable.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  instances.[N].protectable.vault.resources.[N].id
    string    待备份资源id
  instances.[N].protectable.vault.resources.[N].name
    string    待备份资源名称
  instances.[N].protectable.vault.resources.[N].protect_status
    string    保护状态
  instances.[N].protectable.vault.resources.[N].size
    integer    资源已分配容量,单位为GB
  instances.[N].protectable.vault.resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  instances.[N].protectable.vault.resources.[N].backup_size
    integer    副本大小
  instances.[N].protectable.vault.resources.[N].backup_count
    integer    副本数量
  instances.[N].protectable.vault.resources.[N].auto_protect
    boolean    是否跟随存储库自动备份策略进行备份
  instances.[N].protectable.vault.tags.[N].key
    string    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  instances.[N].protectable.vault.tags.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  instances.[N].protectable.vault.enterprise_project_id
    string    企业项目id，默认为‘0’。
  instances.[N].protectable.vault.auto_bind
    boolean    是否自动绑定，默认为false，不支持。
  instances.[N].protectable.vault.bind_rules.tags.[N].key
    string    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  instances.[N].protectable.vault.bind_rules.tags.[N].value
    string    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  instances.[N].protectable.vault.user_id
    string    用户id
  instances.[N].protectable.vault.created_at
    string    创建时间,例如:"2020-02-05T10:38:34.209782"
  instances.[N].protectable.vault.auto_expand
    boolean    是否开启存储库自动扩容能力（只支持按需存储库）。
  instances.[N].protectable.vault.smn_notify
    boolean    存储库smn消息通知开关
  instances.[N].protectable.vault.threshold
    integer    存储库容量阈值，已用容量占总容量达到此百分比即发送相关通知
  instances.[N].protectable.vault.sys_lock_source_service
    string    用于标识SMB服务
  instances.[N].protectable.vault.locked
    boolean    用于标识该存储库是否已锁定
  instances.[N].protectable.vault.availability_zone
    string    存储库可用区信息，最大支持32字符。
  instances.[N].protectable.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  instances.[N].protectable.vault.resources.[N].id
    string    待备份资源id
  instances.[N].protectable.vault.resources.[N].name
    string    待备份资源名称
  instances.[N].protectable.vault.resources.[N].protect_status
    string    保护状态
  instances.[N].protectable.vault.resources.[N].size
    integer    资源已分配容量,单位为GB
  instances.[N].protectable.vault.resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  instances.[N].protectable.vault.resources.[N].backup_size
    integer    副本大小
  instances.[N].protectable.vault.resources.[N].backup_count
    integer    副本数量
  instances.[N].protectable.vault.resources.[N].auto_protect
    boolean    是否跟随存储库自动备份策略进行备份
  instances.[N].protectable.vault.updated_at
    string    更新时间,例如:"2020-02-05T10:38:34.209782"
  instances.[N].protectable.vault.version
    string    版本
  instances.[N].protectable.vault.sys_lock_source_service
    string    用于标识SMB服务
  instances.[N].protectable.vault.locked
    boolean    用于标识该存储库是否已锁定
  instances.[N].protectable.message
    string    资源不可备份的原因信息，当资源可保护性检验失败时才有该字段。
  instances.[N].size
    integer    大小，单位GB
  instances.[N].status
    string    资源状态
  instances.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "children": [
        {
          "children": [],
          "detail": {
            "attachments": [
              {
                "attached_at": "2019-05-08T06:55:26.563986",
                "attachment_id": "e16631fa-0522-4ac8-8f78-19db435caf68",
                "device": "/dev/vda",
                "host_name": null,
                "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
                "server_id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
                "volume_id": "13eb535f-8635-4faf-9f08-584d21e78f0a"
              }
            ],
            "availability_zone": "cn-cmcc1a-01",
            "bootable": "true",
            "consistencygroup_id": null,
            "created_at": "2019-05-08T06:54:58.477749",
            "description": null,
            "encrypted": false,
            "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
            "links": [
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/v2/3aec9116a6a5487ca14987121d2818fe/volumes/13eb535f-8635-4faf-9f08-584d21e78f0a",
                "rel": "self"
              },
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/3aec9116a6a5487ca14987121d2818fe/volumes/13eb535f-8635-4faf-9f08-584d21e78f0a",
                "rel": "bookmark"
              }
            ],
            "metadata": {
              "attached_mode": "rw",
              "policy": "2ecbcffd-08ba-43f7-bf8d-95daba753464",
              "readonly": "False"
            },
            "multiattach": false,
            "name": "no_delete_for_cbr_interface-volume-0000",
            "os-vol-host-attr:host": "cn-cmcc1a-03.cn-cmcc1#kvm_fusionstorage",
            "os-vol-mig-status-attr:migstat": null,
            "os-vol-mig-status-attr:name_id": null,
            "os-vol-tenant-attr:tenant_id": "3aec9116a6a5487ca14987121d2818fe",
            "replication_status": "disabled",
            "shareable": false,
            "size": 40,
            "snapshot_id": null,
            "source_volid": null,
            "status": "in-use",
            "updated_at": "2019-05-08T08:33:07.855484",
            "user_id": "3204777a731c4ebea330350c04f41b92",
            "volume_image_metadata": {
              "__account_code": "",
              "__backup_id": "",
              "__data_origin": "file,jingxiang:CentOS-7.2-64bit.zvhd2",
              "__description": "",
              "__image_location": "172.100.45.130:443:pcsimsf8bd00bf6c304d2e8cf4e2beb0aed702:703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "__image_size": "3295645696",
              "__image_source_type": "uds",
              "__imagetype": "gold",
              "__isregistered": "true",
              "__originalimagename": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "__os_bit": "64",
              "__os_type": "Linux",
              "__os_version": "CentOS 7.2 64bit",
              "__platform": "CentOS",
              "__productcode": "",
              "__quick_start": "true",
              "__root_origin": "file",
              "__support_diskintensive": "true",
              "__support_kvm": "true",
              "__support_xen": "true",
              "checksum": "99914b932bd37a50b983c5e7c90ae93b",
              "container_format": "bare",
              "disk_format": "vhd",
              "image_id": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "image_name": "CentOS7.2-cloudinit",
              "min_disk": "40",
              "min_ram": "0",
              "size": "2",
              "virtual_env_type": "FusionCompute"
            },
            "volume_type": "SATA"
          },
          "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
          "name": "no_delete_for_cbr_interface-volume-0000",
          "size": 40,
          "status": "in-use",
          "type": "OS::Cinder::Volume"
        },
        {
          "children": [],
          "detail": {
            "attachments": [
              {
                "attached_at": "2019-05-08T06:56:25.891730",
                "attachment_id": "3b32cb75-bd96-493b-8fb2-13f063c876d5",
                "device": "/dev/vdb",
                "host_name": null,
                "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "server_id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
                "volume_id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99"
              }
            ],
            "availability_zone": "cn-cmcc1a-01",
            "bootable": "false",
            "consistencygroup_id": null,
            "created_at": "2019-03-26T09:30:46.783578",
            "description": null,
            "encrypted": false,
            "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
            "links": [
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/v2/3aec9116a6a5487ca14987121d2818fe/volumes/8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "rel": "self"
              },
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/3aec9116a6a5487ca14987121d2818fe/volumes/8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "rel": "bookmark"
              }
            ],
            "metadata": {
              "attached_mode": "rw",
              "hw:passthrough": "false",
              "policy": "cf3274fc-d23e-4c12-8be7-1e41b3c2faea",
              "readonly": "False"
            },
            "multiattach": false,
            "name": "volume-f926-0001",
            "os-vol-host-attr:host": "cn-cmcc1a-01.cn-cmcc1#FusionStorage",
            "os-vol-mig-status-attr:migstat": null,
            "os-vol-mig-status-attr:name_id": null,
            "os-vol-tenant-attr:tenant_id": "3aec9116a6a5487ca14987121d2818fe",
            "replication_status": "disabled",
            "shareable": false,
            "size": 10,
            "snapshot_id": null,
            "source_volid": null,
            "status": "in-use",
            "updated_at": "2019-05-08T06:56:26.207240",
            "user_id": "f3d66502790d4ddaadef5056059ed8f4",
            "volume_type": "SATA"
          },
          "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
          "name": "volume-f926-0001",
          "size": 10,
          "status": "in-use",
          "type": "OS::Cinder::Volume"
        }
      ],
      "detail": {
        "OS-DCF:diskConfig": "MANUAL",
        "OS-EXT-AZ:availability_zone": "cn-cmcc1a-01",
        "OS-EXT-SRV-ATTR:host": "cn-cmcc1a-03.cn-cmcc1",
        "OS-EXT-SRV-ATTR:hostname": "no-delete-for-cbr-interface",
        "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova003@36",
        "OS-EXT-SRV-ATTR:instance_name": "instance-0004456e",
        "OS-EXT-SRV-ATTR:kernel_id": "",
        "OS-EXT-SRV-ATTR:launch_index": 0,
        "OS-EXT-SRV-ATTR:ramdisk_id": "",
        "OS-EXT-SRV-ATTR:reservation_id": "r-kpb5xckf",
        "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
        "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiQ5c1FaeXIkdnk5N1pGYXg5WUpRTUpPRElGdGdjYnovTUdEZ1dad3E4VTM1dWE4MjQxTmtDTG1GRjJUUm1BdnZSQnNCLy93VER0aFVRNUt0Z1p6dUlrenp2NmQwYTAnIHwgY2hwYXNzd2QgLWU7",
        "OS-EXT-STS:power_state": 1,
        "OS-EXT-STS:task_state": null,
        "OS-EXT-STS:vm_state": "active",
        "OS-SRV-USG:launched_at": "2019-05-08T06:55:38.000000",
        "OS-SRV-USG:terminated_at": null,
        "accessIPv4": "",
        "accessIPv6": "",
        "addresses": {
          "94b88790-c906-4450-b7c2-1c2b1ea639bf": [
            {
              "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:9b:9d:af",
              "OS-EXT-IPS:port_id": "f22f531a-d38a-480b-b59e-f7e5db0dcdcc",
              "OS-EXT-IPS:type": "fixed",
              "addr": "192.168.1.44",
              "version": 4
            },
            {
              "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:9b:9d:af",
              "OS-EXT-IPS:port_id": "f22f531a-d38a-480b-b59e-f7e5db0dcdcc",
              "OS-EXT-IPS:type": "floating",
              "addr": "100.78.0.199",
              "version": 4
            }
          ]
        },
        "config_drive": "",
        "created": "2019-05-08T06:55:22Z",
        "description": "",
        "enterprise_project_id": "0",
        "flavor": {
          "disk": "0",
          "id": "s3.small.1",
          "name": "s3.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "179f22cafe6b951921bd6deb3b13a978df620427fb37bbb7c619de98",
        "host_status": "UP",
        "id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
        "image": "",
        "key_name": null,
        "locked": false,
        "metadata": {
          "cascaded.instance_extrainfo": "",
          "charging_mode": "0",
          "image_name": "CentOS7.2-cloudinit",
          "metering.cloudServiceType": "sys.service.type.ec2",
          "metering.image_id": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
          "metering.imagetype": "gold",
          "metering.resourcespeccode": "s3.small.1.linux",
          "metering.resourcetype": "1",
          "os_bit": "64",
          "os_type": "Linux",
          "virtual_env_type": "FusionCompute",
          "vpc_id": "94b88790-c906-4450-b7c2-1c2b1ea639bf"
        },
        "name": "no_delete_for_cbr_interface",
        "os-extended-volumes:volumes_attached": [
          {
            "bootIndex": 0,
            "delete_on_termination": false,
            "device": "/dev/vda",
            "id": "13eb535f-8635-4faf-9f08-584d21e78f0a"
          },
          {
            "bootIndex": null,
            "delete_on_termination": false,
            "device": "/dev/vdb",
            "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99"
          }
        ],
        "os:scheduler_hints": {},
        "progress": 0,
        "security_groups": [
          {
            "name": "default"
          }
        ],
        "status": "ACTIVE",
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": [],
        "tenant_id": "3aec9116a6a5487ca14987121d2818fe",
        "updated": "2019-05-08T06:57:02Z",
        "user_id": "f3d66502790d4ddaadef5056059ed8f4"
      },
      "id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
      "name": "no_delete_for_cbr_interface",
      "protectable": {
        "code": "",
        "reason": "",
        "result": true,
        "vault": null
      },
      "size": 50,
      "status": "ACTIVE",
      "type": "OS::Nova::Server"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
