# UpdateVault

根据存储库ID修改存储库

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/vaults/{{vault_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    存储库ID
  --vault.auto_bind
    optional    boolean    body    是否支持自动挂载
  --vault.auto_expand
    optional    boolean    body    是否自动扩容。按需存储库支持自动扩容，包周期存储库不支持扩容。
  --vault.billing.consistent_level
    optional    string    body    存储库规格
  --vault.billing.size
    optional    integer    body    存储库大小，单位为GB
  --vault.bind_rules.tags.[N].key
    optional    string    body    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.locked
    optional    boolean    body    用于标识当前存储库是否已锁定
  --vault.name
    optional    string    body    存储库名称
  --vault.smn_notify
    optional    boolean    body    发送smn通知开关
  --vault.threshold
    optional    integer    body    存储库容量阈值，存储库已用容量和总容量的百分比超过该值，若smn_notify为开，将发送相关通知。
```

## 请求示例

1. 执行 `hcloud CBR UpdateVault --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR UpdateVault --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "billing": {
        "consistent_level": "value",
        "size": 1
      },
      "bind_rules": {
        "tags": [
          {
            "key": "value",
            "value": "value"
          }
        ]
      },
      "locked": true,
      "name": "value",
      "smn_notify": true,
      "threshold": 1
    }
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR UpdateVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    boolean    是否开启存储库自动扩容能力（只支持按需存储库）。
  vault.smn_notify
    boolean    存储库smn消息通知开关
  vault.threshold
    integer    存储库容量阈值，已用容量占总容量达到此百分比即发送相关通知
  vault.sys_lock_source_service
    string    用于标识SMB服务
  vault.locked
    boolean    用于标识该存储库是否已锁定
  vault.availability_zone
    string    存储库可用区信息，最大支持32字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vault": {
    "billing": {
      "allocated": 40,
      "charging_mode": "post_paid",
      "cloud_type": "public",
      "consistent_level": "crash_consistent",
      "object_type": "server",
      "order_id": null,
      "product_id": null,
      "protect_type": "backup",
      "size": 200,
      "spec_code": "vault.backup.server.normal",
      "status": "available",
      "storage_unit": null,
      "used": 0
    },
    "created_at": "2019-05-08T09:31:21.840431",
    "description": "vault_description",
    "enterprise_project_id": "0",
    "id": "2402058d-8373-4b0a-b848-d3c0dfdc71a8",
    "name": "vault_name02",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "resources": [
      {
        "extra_info": {
          "exclude_volumes": [
            "bdef09bb-293f-446a-88a4-86e9f14408c4"
          ]
        },
        "id": "97595625-198e-4e4d-879b-9d53f68ba551",
        "name": "ecs-1f0f-0003",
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
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
