# CreateVault

创建存储库

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault.billing.consistent_level
    required    string    body    规格，崩溃一致性（crash_consistent）或应用一致性（app_consistent）
  --vault.billing.object_type
    required    string    body    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  --vault.billing.protect_type
    required    string    body    保护类型：备份（backup）、复制(replication)
  --vault.billing.size
    required    integer    body    容量，单位GB
  --vault.name
    required    string    body    存储库名称
  --vault.resources.[N].id
    required    string    body    **参数解释：**
    待备份资源ID，获取方法请参见[查询存储库绑定资源信息](ShowVault.xml)，[查询资源可保护性](ShowProtectable.xml)
    **约束限制：**
    需要该资源暂未绑定到存储库中，且属于可备份的状态
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --vault.resources.[N].type
    required    string    body    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  --vault.auto_bind
    optional    boolean    body    是否支持自动挂载。
  --vault.auto_expand
    optional    boolean    body    [是否开启存储库自动扩容能力（只支持按需存储库）。](tag:hws,hws_hk)
    [是否开启存储库自动扩容能力。](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,hcso_dt)
  --vault.availability_zone
    optional    string    body    存储库可用区信息，最大支持32字符。
  --vault.backup_name_prefix
    optional    string    body    备份名称前缀，设置后该存储库自动备份产生的备份副本都将携带该备份名称前缀
  --vault.backup_policy_id
    optional    string    body    备份策略ID，不设置时为null，不自动备份。
  --vault.billing.charging_mode
    optional    string    body    创建模式，按需：post_paid，包周期：pre_paid，默认为post_paid
  --vault.billing.cloud_type
    optional    string    body    云平台，公有云或者混合云
  --vault.billing.console_url
    optional    string    body    跳转URL
  --vault.billing.is_auto_pay
    optional    boolean    body    是否自动付费，默认为不自动付费
  --vault.billing.is_auto_renew
    optional    boolean    body    到期后是否自动续期，默认不续期
  --vault.billing.is_multi_az
    optional    boolean    body    存储库多az属性，默认为false
  --vault.billing.period_num
    optional    integer    body    创建类型的数量，charging_mode为pre_paid必填
  --vault.billing.period_type
    optional    string    body    创建类型，charging_mode为pre_paid必填，按年(year)或者按月(month)
  --vault.bind_rules.tags.[N].key
    optional    string    body    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.demand_billing
    optional    boolean    body    存储库使用是否允许超出容量，只有创建包周期存储库时才允许该值为 true
  --vault.description
    optional    string    body    描述
  --vault.enterprise_project_id
    optional    string    body    企业项目ID，默认为‘0’。
  --vault.locked
    optional    boolean    body    用于标识该存储库是否已锁定
  --vault.resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  --vault.resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    卷ID，仅支持uuid
  --vault.resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    操作系统类型
  --vault.resources.[N].name
    optional    string    body    名称
  --vault.smn_notify
    optional    boolean    body    存储库smn消息通知开关。
    默认值为 true。
  --vault.sys_lock_source_service
    optional    string    body    用于标识SMB服务，您可以设置为SMB或者空
  --vault.tags.[N].key
    optional    string    body    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  --vault.tags.[N].value
    optional    string    body    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  --vault.threshold
    optional    integer    body    存储库容量阈值，已用容量占总容量达到此百分比，将根据 smn_notify 参数设置选择是否发送相关通知。
    默认值为：80
    最大值：100
    最小值：1
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR CreateVault --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR CreateVault --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "availability_zone": "string",
      "backup_name_prefix": "string",
      "backup_policy_id": "string",
      "billing": {
        "charging_mode": "post_paid",
        "cloud_type": "public",
        "consistent_level": "app_consistent",
        "console_url": "string",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "is_multi_az": true,
        "object_type": "server",
        "period_num": 0,
        "period_type": "year",
        "protect_type": "backup",
        "size": 0
      },
      "bind_rules": {
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ]
      },
      "demand_billing": true,
      "description": "string",
      "enterprise_project_id": "string",
      "locked": true,
      "name": "string",
      "resources": [
        {
          "extra_info": {
            "exclude_volumes": [
              {}
            ],
            "include_volumes": [
              {
                "id": "string",
                "os_version": "string"
              }
            ]
          },
          "id": "string",
          "name": "string",
          "type": "string"
        }
      ],
      "smn_notify": true,
      "sys_lock_source_service": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "threshold": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR CreateVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vault.billing.allocated
    integer    已分配容量，单位GB
  vault.billing.charging_mode
    string    创建模式
  vault.billing.cloud_type
    string    云平台
  vault.billing.consistent_level
    string    崩溃一致性（crash_consistent）或应用一致性（app_consistent）
  vault.billing.object_type
    string    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  vault.billing.order_id
    string    订单ID
  vault.billing.product_id
    string    产品ID
  vault.billing.protect_type
    string    保护类型
  vault.billing.size
    integer    容量，单位GB
  vault.billing.spec_code
    string    规格编码: 云服务备份存储库:vault.backup.server.normal;云硬盘备份存储库:vault.backup.volume.normal;文件备份存储库:vault.backup.turbo.normal;数据库备份存储库:vault.backup.database.normal;混合云备份存储库:vault.hybrid.server.normal;复制备份存储库:vault.replication.server.normal
  vault.billing.status
    string    存储库状态
  vault.billing.storage_unit
    string    存储库桶名
  vault.billing.used
    integer    已使用容量，单位MB
  vault.billing.frozen_scene
    string    冻结场景
  vault.billing.is_multi_az
    boolean    存储库多az属性
  vault.description
    string    存储库自定义描述信息。
  vault.id
    string    存储库ID
  vault.name
    string    存储库名称
  vault.project_id
    string    项目ID
  vault.provider_id
    string    存储库资源类型id
  vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  vault.resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  vault.resources.[N].id
    string    待备份资源id
  vault.resources.[N].name
    string    待备份资源名称
  vault.resources.[N].protect_status
    string    保护状态
  vault.resources.[N].size
    integer    资源已分配容量,单位为GB
  vault.resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  vault.resources.[N].backup_size
    integer    副本大小
  vault.resources.[N].backup_count
    integer    副本数量
  vault.resources.[N].auto_protect
    boolean    是否跟随存储库自动备份策略进行备份
  vault.tags.[N].key
    string    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  vault.tags.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  vault.enterprise_project_id
    string    企业项目id，默认为‘0’。
  vault.auto_bind
    boolean    是否自动绑定，默认为false，不支持。
  vault.bind_rules.tags.[N].key
    string    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vault.bind_rules.tags.[N].value
    string    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vault.user_id
    string    用户id
  vault.created_at
    string    创建时间,例如:"2020-02-05T10:38:34.209782"
  vault.auto_expand
    boolean    [是否开启存储库自动扩容能力（只支持按需存储库）。](tag:hws,hws_hk)
    [是否开启存储库自动扩容能力。](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm,hcso_dt)
  vault.smn_notify
    boolean    存储库smn消息通知开关
  vault.threshold
    integer    存储库容量阈值，已用容量占总容量达到此百分比即发送相关通知
  vault.backup_name_prefix
    string    备份名称前缀
  vault.demand_billing
    boolean    是否允许使用超出存储库容量
  vault.cbc_delete_count
    integer    存储库删除次数
  vault.frozen
    boolean    存储库是否冻结
  vault.sys_lock_source_service
    string    用于标识SMB服务
  vault.locked
    boolean    用于标识该存储库是否已锁定
  vault.availability_zone
    string    存储库可用区信息，最大支持32字符。
  orders.[N].cloudServiceId
    string    云服务ID
  orders.[N].orderId
    string    订单ID
  orders.[N].subscribeResult
    integer    订购结果，1：成功；0：失败
  orders.[N].resourceId
    string    包周期资源预生成资源id。
  retCode
    integer    包周期订购结果（仅包周期创建时显示）
  errText
    string    包周期创建错误信息（仅包周期创建时显示）
  error_code
    string    包周期创建错误码（仅包周期创建时显示）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vault": {
    "auto_bind": false,
    "billing": {
      "allocated": 40,
      "charging_mode": "post_paid",
      "cloud_type": "public",
      "consistent_level": "crash_consistent",
      "object_type": "server",
      "order_id": null,
      "product_id": null,
      "protect_type": "backup",
      "size": 100,
      "spec_code": "vault.backup.server.normal",
      "status": "available",
      "storage_unit": null,
      "used": 0
    },
    "created_at": "2019-05-23T12:51:10.071232",
    "description": "vault_description",
    "enterprise_project_id": "0",
    "id": "ad7627ae-5b0b-492e-b6bd-cd809b745197",
    "name": "vault_name",
    "project_id": "fc347bc64ccd4589ae52e4f44b7433c7",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "resources": [
      {
        "backup_count": 0,
        "backup_size": 0,
        "extra_info": {
          "exclude_volumes": [
            "1855eb9a-2b5e-4938-a9f0-aea08b6f9243",
            "5a51e8b3-2f65-4045-896f-f8ffae14b064"
          ]
        },
        "id": "23a320a5-3efd-4568-b1aa-8dd9183cc64c",
        "name": "ecs-b977-0002",
        "protect_status": "available",
        "size": 40,
        "type": "OS::Nova::Server"
      }
    ],
    "tags": [
      {
        "key": "key01",
        "value": "value01"
      }
    ],
    "user_id": "38d65be2ecd840d19046e239e841a734"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
