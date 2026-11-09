# ShowVaultResourceInstances

使用标签过滤实例

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vault/resource_instances/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    云备份企业项目ID，获取企业项目ID请参考[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)(tag:hws)[查询企业项目列表](https://support.huaweicloud.com/intl/zh-cn/api-em/zh-cn_topic_0121230880.html)(tag:hws_hk)[《企业管理API参考》“查询企业项目列表”章节](tag:ctc,dt,tm,sbc,hws_eu,fcs_vm,hcso_dt,srg)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action
    required    string    body    操作标识取值范围为："filter", "count"。如果是filter就是分页查询，如果是count只需按照条件将总条数返回即可
  --cloud_type
    optional    string    body    云类型
  --limit
    optional    string    body    查询记录数（action为count时无此参数）如果action为filter时，默认为1000，limit最小值为1，limit最大值为1000, 不在范围内报错。返回的结果中记录数不超过limit。
  --matches.[N].key
    optional    string    body    键。
    key取值范围为："resource_name"，资源名称
  --matches.[N].value
    optional    string    body    值。
    最大长度255个字符。
    key为"resource_name"时，value为空字符串时精确匹配，为非空字符串时模糊匹配。
  --not_tags.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    不允许为空字符串。
    
    前后的空格会被丢弃。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    values中最多包含10个value。
    
    每个value最大长度255个unicode字符。前后的空格会被丢弃。
    
    values中value不允许重复。
    
    values中多个value之间是"或"的关系。
    
    values允许为空列表，value允许为空字符串。
    
    values如果为空列表，表示任意值。
    
    \*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配，不能只传入“\*”。
  --not_tags_any.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    不允许为空字符串。
    
    前后的空格会被丢弃。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    values中最多包含10个value。
    
    每个value最大长度255个unicode字符。前后的空格会被丢弃。
    
    values中value不允许重复。
    
    values中多个value之间是"或"的关系。
    
    values允许为空列表，value允许为空字符串。
    
    values如果为空列表，表示任意值。
    
    \*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配，不能只传入“\*”。
  --object_type
    optional    string    body    资源类型
  --offset
    optional    string    body    索引位置（action为count时无此参数）如果action为filter时，默认为0，offset最小值为0。返回的结果中第一条记录为符合查询条件的第offset+1条记录。
  --sys_tags.[N].key
    optional    string    body    键。 
    系统标签的key，从白名单中取，不能随意定义。
    目前仅支持 _sys_enterprise_project_id字段，对应 的value为企业项目ID。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值列表。 
    目前仅会用到企业项目ID，其中默 认的企业项目ID为“0”。
  --tags.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    不允许为空字符串。
    
    前后的空格会被丢弃。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    values中最多包含10个value。
    
    每个value最大长度255个unicode字符。前后的空格会被丢弃。
    
    values中value不允许重复。
    
    values中多个value之间是"或"的关系。
    
    values允许为空列表，value允许为空字符串。
    
    values如果为空列表，表示任意值。
    
    \*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配，不能只传入“\*”。
  --tags_any.[N].key
    optional    string    body    键。
    
    最大长度127个unicode字符。
    
    不允许为空字符串。
    
    前后的空格会被丢弃。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
    
    values中最多包含10个value。
    
    每个value最大长度255个unicode字符。前后的空格会被丢弃。
    
    values中value不允许重复。
    
    values中多个value之间是"或"的关系。
    
    values允许为空列表，value允许为空字符串。
    
    values如果为空列表，表示任意值。
    
    \*为系统保留字符，如果value是以\*开头表示按照\*后面的值全模糊匹配，不能只传入“\*”。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ShowVaultResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ShowVaultResourceInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "cloud_type": "public",
    "limit": "string",
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "object_type": "server",
    "offset": "string",
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR ShowVaultResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail.vault.billing.allocated
    integer    已分配容量，单位GB
  resources.[N].resource_detail.vault.billing.charging_mode
    string    创建模式
  resources.[N].resource_detail.vault.billing.cloud_type
    string    云平台
  resources.[N].resource_detail.vault.billing.consistent_level
    string    崩溃一致性（crash_consistent）或应用一致性（app_consistent）
  resources.[N].resource_detail.vault.billing.object_type
    string    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）。
  resources.[N].resource_detail.vault.billing.order_id
    string    订单ID
  resources.[N].resource_detail.vault.billing.product_id
    string    产品ID
  resources.[N].resource_detail.vault.billing.protect_type
    string    保护类型
  resources.[N].resource_detail.vault.billing.size
    integer    容量，单位GB
  resources.[N].resource_detail.vault.billing.spec_code
    string    规格编码: 云服务备份存储库:vault.backup.server.normal;云硬盘备份存储库:vault.backup.volume.normal;文件备份存储库:vault.backup.turbo.normal;数据库备份存储库:vault.backup.database.normal;混合云备份存储库:vault.hybrid.server.normal;复制备份存储库:vault.replication.server.normal
  resources.[N].resource_detail.vault.billing.status
    string    存储库状态
  resources.[N].resource_detail.vault.billing.storage_unit
    string    存储库桶名
  resources.[N].resource_detail.vault.billing.used
    integer    已使用容量，单位MB
  resources.[N].resource_detail.vault.billing.frozen_scene
    string    冻结场景
  resources.[N].resource_detail.vault.billing.is_multi_az
    boolean    存储库多az属性
  resources.[N].resource_detail.vault.description
    string    存储库自定义描述信息。
  resources.[N].resource_detail.vault.id
    string    存储库ID
  resources.[N].resource_detail.vault.name
    string    存储库名称
  resources.[N].resource_detail.vault.project_id
    string    项目ID
  resources.[N].resource_detail.vault.provider_id
    string    存储库资源类型id
  resources.[N].resource_detail.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  resources.[N].resource_detail.vault.resources.[N].extra_info.include_volumes.[N].id
    string    卷ID，仅支持uuid
  resources.[N].resource_detail.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    操作系统类型
  resources.[N].resource_detail.vault.resources.[N].id
    string    待备份资源id
  resources.[N].resource_detail.vault.resources.[N].name
    string    待备份资源名称
  resources.[N].resource_detail.vault.resources.[N].protect_status
    string    保护状态
  resources.[N].resource_detail.vault.resources.[N].size
    integer    资源已分配容量,单位为GB
  resources.[N].resource_detail.vault.resources.[N].type
    string    待备份资源的类型, 云服务器: OS::Nova::Server, 云硬盘: OS::Cinder::Volume, 裸金属服务器: OS::Ironic::BareMetalServer, 线下本地服务器: OS::Native::Server, 弹性文件系统: OS::Sfs::Turbo, 云桌面：OS::Workspace::DesktopV2
  resources.[N].resource_detail.vault.resources.[N].backup_size
    integer    副本大小
  resources.[N].resource_detail.vault.resources.[N].backup_count
    integer    副本数量
  resources.[N].resource_detail.vault.resources.[N].auto_protect
    boolean    是否跟随存储库自动备份策略进行备份
  resources.[N].resource_detail.vault.tags.[N].key
    string    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  resources.[N].resource_detail.vault.tags.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  resources.[N].resource_detail.vault.enterprise_project_id
    string    企业项目id，默认为‘0’。
  resources.[N].resource_detail.vault.auto_bind
    boolean    是否自动绑定，默认为false，不支持。
  resources.[N].resource_detail.vault.bind_rules.tags.[N].key
    string    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  resources.[N].resource_detail.vault.bind_rules.tags.[N].value
    string    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  resources.[N].resource_detail.vault.user_id
    string    用户id
  resources.[N].resource_detail.vault.created_at
    string    创建时间,例如:"2020-02-05T10:38:34.209782"
  resources.[N].resource_detail.vault.auto_expand
    boolean    是否开启存储库自动扩容能力（只支持按需存储库）。
  resources.[N].resource_detail.vault.smn_notify
    boolean    存储库smn消息通知开关
  resources.[N].resource_detail.vault.threshold
    integer    存储库容量阈值，已用容量占总容量达到此百分比即发送相关通知
  resources.[N].resource_detail.vault.sys_lock_source_service
    string    用于标识SMB服务
  resources.[N].resource_detail.vault.locked
    boolean    用于标识该存储库是否已锁定
  resources.[N].resource_detail.vault.availability_zone
    string    存储库可用区信息，最大支持32字符。
  resources.[N].tags.[N].key
    string    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    key只能由中文，字母，数字，“-”，“_”组成。
  resources.[N].tags.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    value只能由中文，字母，数字，“-”，“_”，“.”组成。
  resources.[N].resource_name
    string    资源名称
  resources.[N].sys_tags.[N].key
    string    键。 
    系统标签的key，从白名单中取，不能随意定义。
    目前仅支持 _sys_enterprise_project_id字段，对应 的value为企业项目ID。
  resources.[N].sys_tags.[N].value
    string    值。 
    目前仅会用到企业项目ID，其中默认的企业项目ID为“0”。
  total_count
    integer    符合查询条件的资源总个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "vault": {
          "auto_bind": false,
          "auto_expand": false,
          "billing": {
            "allocated": 0,
            "charging_mode": "pre_paid",
            "cloud_type": "public",
            "consistent_level": "crash_consistent",
            "frozen_scene": null,
            "is_multi_az": false,
            "object_type": "server",
            "order_id": "CS23042116192E6CZ",
            "partner_bp_id": null,
            "product_id": "00301-231151-0--0",
            "protect_type": "backup",
            "size": 100,
            "spec_code": "vault.backup.server.normal",
            "status": "available",
            "storage_unit": null,
            "used": 0
          },
          "bind_rules": {},
          "created_at": "2023-04-21T08:20:43.021936",
          "description": null,
          "enterprise_project_id": "0",
          "id": "e54f7854-8de8-4f98-acf1-65f330bfe877",
          "name": "vault-7698-api-test",
          "project_id": "667230ba418f48f1996329f174693053",
          "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
          "resources": [],
          "smn_notify": true,
          "tags": [],
          "threshold": 80,
          "user_id": "0ae13f012b80d2d81f11c0129285d34b"
        }
      },
      "resource_id": "e54f7854-8de8-4f98-acf1-65f330bfe877",
      "resource_name": "vault-7698-api-test",
      "tags": []
    }
  ],
  "total_count": 7
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
