# ListVault

查询存储库列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/vaults`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    **参数解释：**
    存储库可用区信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --cloud_type
    optional    string    query    云类型
  --enterprise_project_id
    optional    string    query    企业项目id或all_granted_eps，all_granted_eps表示查询用户有权限的所有企业项目id
  --id
    optional    array<string>    query    存储库ID
  --limit
    optional    integer    query    每页显示条目数，正整数
  --name
    optional    string    query    存储库名称
  --object_type
    optional    string    query    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  --offset
    optional    integer    query    偏移值,正整数
  --policy_id
    optional    string    query    策略ID
  --protect_type
    optional    string    query    保护类型
  --resource_ids
    optional    string    query    资源id，支持多资源，以英文逗号分隔
  --status
    optional    string    query    状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ListVault --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ListVault --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "cloud_type": "value",
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "object_type": "value",
    "offset": 1,
    "policy_id": "value",
    "protect_type": "value",
    "resource_ids": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR ListVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vaults.[N].billing.allocated
    integer    已分配容量，单位GB
  vaults.[N].billing.charging_mode
    string    创建模式
  vaults.[N].billing.cloud_type
    string    云平台
  vaults.[N].billing.consistent_level
    string    崩溃一致性（crash_consistent）或应用一致性（app_consistent）
  vaults.[N].billing.object_type
    string    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  vaults.[N].billing.order_id
    string    订单ID
  vaults.[N].billing.product_id
    string    产品ID
  vaults.[N].billing.protect_type
    string    保护类型
  vaults.[N].billing.size
    integer    容量，单位GB
  vaults.[N].billing.spec_code
    string    规格编码: 云服务备份存储库:vault.backup.server.normal;云硬盘备份存储库:vault.backup.volume.normal;文件备份存储库:vault.backup.turbo.normal;数据库备份存储库:vault.backup.database.normal;混合云备份存储库:vault.hybrid.server.normal;复制备份存储库:vault.replication.server.normal
  vaults.[N].billing.status
    string    存储库状态
  vaults.[N].billing.storage_unit
    string    存储库桶名
  vaults.[N].billing.used
    integer    已使用容量，单位MB
  vaults.[N].billing.frozen_scene
    string    冻结场景
  vaults.[N].billing.is_multi_az
    boolean    存储库多az属性
  vaults.[N].description
    string    存储库自定义描述信息。
  vaults.[N].id
    string    存储库ID
  vaults.[N].name
    string    存储库名称
  vaults.[N].project_id
    string    项目ID
  vaults.[N].provider_id
    string    存储库资源类型id
  vaults.[N].resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  vaults.[N].resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  vaults.[N].resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  vaults.[N].resources.[N].id
    string    待备份资源id
  vaults.[N].resources.[N].name
    string    待备份资源名称
  vaults.[N].resources.[N].protect_status
    string    保护状态
  vaults.[N].resources.[N].size
    integer    资源已分配容量,单位为GB
  vaults.[N].resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  vaults.[N].resources.[N].backup_size
    integer    副本大小
  vaults.[N].resources.[N].backup_count
    integer    副本数量
  vaults.[N].resources.[N].auto_protect
    boolean    是否跟随存储库自动备份策略进行备份
  vaults.[N].tags.[N].key
    string    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  vaults.[N].tags.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  vaults.[N].enterprise_project_id
    string    企业项目id，默认为‘0’。
  vaults.[N].auto_bind
    boolean    是否自动绑定，默认为false，不支持。
  vaults.[N].bind_rules.tags.[N].key
    string    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vaults.[N].bind_rules.tags.[N].value
    string    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  vaults.[N].user_id
    string    用户id
  vaults.[N].created_at
    string    创建时间,例如:"2020-02-05T10:38:34.209782"
  vaults.[N].auto_expand
    boolean    是否开启存储库自动扩容能力（只支持按需存储库）。
  vaults.[N].smn_notify
    boolean    存储库smn消息通知开关
  vaults.[N].threshold
    integer    存储库容量阈值，已用容量占总容量达到此百分比即发送相关通知
  vaults.[N].sys_lock_source_service
    string    用于标识SMB服务
  vaults.[N].locked
    boolean    用于标识该存储库是否已锁定
  vaults.[N].availability_zone
    string    存储库可用区信息，最大支持32字符。
  count
    integer    存储库个数
  limit
    integer    每页显示的条目数量
  offset
    integer    偏移量，表示从此偏移量开始查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 50,
  "vaults": [
    {
      "auto_bind": false,
      "auto_expand": false,
      "billing": {
        "allocated": 0,
        "charging_mode": "post_paid",
        "cloud_type": "public",
        "consistent_level": "crash_consistent",
        "frozen_scene": null,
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
      "bind_rules": {},
      "created_at": "2020-09-04T06:57:37.343535",
      "description": null,
      "enterprise_project_id": "0",
      "id": "a335f9e1-1628-4c64-a7be-38656e5ec19c",
      "name": "vault-8538",
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resources": [],
      "tags": [],
      "user_id": "aa2999fa5ae640f28926f8fd79188934"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
