# CreatePostPaidVault

创建包周期存储库

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault.billing.charging_mode
    required    string    body    计费模式，仅支持填写pre_paid：代表包年/包月模式
  --vault.billing.consistent_level
    required    string    body    [功能描述：存储库规格。取值范围：app_consistent: 应用一致性，crash_consistent: 崩溃一致性。默认取值不涉及。](tag:hws,hws_hk,fcs_vm,ctc,tm,g42,hk_g42)
    [功能描述：存储库规格。取值范围：crash_consistent: 崩溃一致性。默认取值不涉及。](tag:dt,ocb,tlf,sbc,hcso_dt)
  --vault.billing.object_type
    required    string    body    [对象类型，支持"server", "disk", "turbo", "workspace", "vmware", "rds"和"file"共七种。server：云服务器，disk：云硬盘，turbo：文件系统，workspace：云桌面，vmware：VMware，rds：关系型数据库，file：文件。默认取值不涉及。](tag:hws,hws_hk)
    [对象类型，支持"server", "disk"和"turbo"共三种。server：云服务器，disk：云硬盘，turbo：文件系统。默认取值不涉及。](tag:ctc,fcs_vm,ocb,hk_g42,sbc,hws_ocb)
    [对象类型，支持"server"和"disk"共两种。server：云服务器，disk：云硬盘。默认取值不涉及。](tag:dt,tlf,tm,cmcc,hcso_dt)
    [对象类型，支持"server", "disk", "turbo"和"workspace"共四种。server：云服务器，disk：云硬盘，turbo：文件系统，workspace：云桌面。默认取值不涉及。](tag:g42)
  --vault.billing.period_num
    required    integer    body    功能说明：订购周期数，charging_mode为pre_paid时period_num参数会生效，并且period_num参数为为必选。默认取值不涉及。
    取值范围：[1-9]
  --vault.billing.period_type
    required    string    body    功能说明：订购周期单位。charging_mode参数为pre_paid时period_type参数会生效，并且period_type参数为必选。默认取值不涉及。
    取值范围：
    - month：月
    - year：年
  --vault.billing.protect_type
    required    string    body    保护类型，默认取值不涉及。取值范围如下：
    [backup：备份，replication：复制](tag:hws,hws_hk,ocb,hws_ocb)
    [backup：备份](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk_g42,sbc,hcso_dt)
  --vault.billing.size
    required    integer    body    资源容量大小，单位GB，取值范围：10-10485760，默认取值不涉及。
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
    optional    boolean    body    功能说明：是否支持自动挂载。默认为false。
    取值范围：
    - true：支持自动挂载
    - false：不支持自动挂载
  --vault.auto_expand
    optional    boolean    body    功能说明：是否开启存储库自动扩容能力（只支持按需存储库），默认为false。
    取值范围：
    - true：支持自动扩容；
    - false：不支持自动扩容。
  --vault.backup_policy_id
    optional    string    body    备份策略ID，默认值为null，不自动备份。
    [获取方法请参见"[获取备份策略ID](https://support.huaweicloud.com/api-cbr/ListPolicies.html)"。](tag:hws)
    [获取方法请参见"[获取备份策略ID](https://support.huaweicloud.com/intl/zh-cn/api-cbr/ListPolicies.html)"。](tag:hws_hk)
  --vault.billing.cloud_type
    optional    string    body    云类型，默认为public，支持类型如下。
    [public：公有云; hybrid: 混合云](tag:hws,hws_hk,ctc)
    [public：公有云](tag:dt,ocb,tlf,sbc,g42,tm,hk_g42)
  --vault.billing.console_url
    optional    string    body    云服务console_url。 订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。（仅手动支付时涉及）。默认取值不涉及。
  --vault.billing.is_auto_pay
    optional    boolean    body    功能说明：是否自动付费，默认为false
    取值范围：
    - true：下单后自动付费
    - false：下单后不自动付费
  --vault.billing.is_auto_renew
    optional    boolean    body    功能说明：到期后是否自动续期，默认为false
    取值范围：
    - true：到期后自动续期
    - false：到期后不自动续期
  --vault.billing.is_double_az
    optional    boolean    body    功能说明：存储库是否具有融合桶属性，即底层备份是否为融合桶备份，默认为false
    取值范围：
    - true：存储库具有融合桶属性
    - false：存储库不具有融合桶属性
  --vault.billing.is_multi_az
    optional    boolean    body    功能说明：存储库是否具有多AZ属性，即底层备份是否为多AZ备份，默认为false
    取值范围：
    - true：存储库具有多AZ属性
    - false：存储库不具有多AZ属性
  --vault.billing.order_id
    optional    string    body    订单 ID，包周期时可选参数，取值范围不涉及，默认取值不涉及。
  --vault.billing.promotion_info
    optional    string    body    促销信息，包周期时可选参数，取值范围不涉及，默认取值不涉及。
  --vault.billing.purchase_mode
    optional    string    body    购买模式，包周期时可选参数，取值范围不涉及，默认取值不涉及。
  --vault.bind_rules.tags.[N].key
    optional    string    body    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.bind_rules.tags.[N].value
    optional    string    body    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  --vault.cross_account
    optional    boolean    body    功能说明：是否为跨账号复制存储库，默认值为false，只有创建跨账号复制存储库时才允许该值为true。
    取值范围：
    - false: 非跨账号复制存储库
    - true: 跨账号复制存储库
  --vault.data_encryption.cmkid
    optional    string    body    存储库的密钥ID。如果为非加密存储库，默认值为None
  --vault.data_encryption.encrypted_algorithm
    optional    string    body    存储库的加密算法类型。如果为非加密存储库，默认值为None
  --vault.description
    optional    string    body    存储库描述，取值范围：最小长度：0，最大长度：255。默认取值不涉及。
  --vault.enterprise_project_id
    optional    string    body    企业项目ID，默认为'0'。
    [获取方法请参见"[获取企业项目ID](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)"。](tag:hws)
    [获取方法请参见"[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/usermanual-em/zh-cn_topic_0126101490.html)"。](tag:hws_hk)
  --vault.locked
    optional    boolean    body    功能说明：用于标识当前存储库是否已锁定，锁定的存储库不支持解锁。默认值为false。
    [关于备份锁定的详细信息，请参考"[开启备份锁定](https://support.huaweicloud.com/usermanual-cbr/cbr_01_0035.html)"。](tag:hws)
    [关于备份锁定的详细信息，请参考"[开启备份锁定](https://support.huaweicloud.com/intl/zh-cn/usermanual-cbr/cbr_01_0035.html)"。](tag:hws_hk)
    取值范围：
    - true：锁定存储库
    - false：不锁定存储库
  --vault.name
    optional    string    body    存储库名称，最大支持64字符，只能由中文、字母、数字、"_"、"-"组成。默认取值不涉及。
  --vault.parameters.combined_order.combined_order_ecs_num
    optional    integer    body    组合订单中 ECS 服务器数量，当前批量最大为 500。
    
    最小值：1
    
    最大值：1000
  --vault.parameters.combined_order.combined_order_id
    optional    string    body    组合订单 ID
  --vault.parameters.combined_order.combined_order_num
    optional    integer    body    组合订单数量。
    
    最小值：1
    
    最大值：1000
  --vault.resources.[N].extra_info.exclude_volumes.[N]
    optional    array<string>    body    需要排除备份的卷id。仅在多系统盘备份特性中有效，排除不需要备份的磁盘。当虚拟机新绑定磁盘时，也能继续排除之前设置不用备份的卷。
  --vault.resources.[N].extra_info.include_volumes.[N].id
    optional    string    body    卷ID，仅支持uuid
  --vault.resources.[N].extra_info.include_volumes.[N].os_version
    optional    string    body    操作系统类型
  --vault.resources.[N].name
    optional    string    body    名称
  --vault.smn_notify
    optional    boolean    body    功能说明：是否发送smn通知开关，默认为true
    取值范围：
    - true：发送smn通知
    - false：不发送smn通知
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
    optional    integer    body    功能说明：存储库容量阈值，存储库已用容量和总容量的百分比超过该值，如果smn_notify为开，将发送相关通知。
    取值范围：[1, 100]，默认值为80。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR CreatePostPaidVault --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR CreatePostPaidVault --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vault": {
      "auto_bind": true,
      "auto_expand": true,
      "backup_policy_id": "string",
      "billing": {
        "charging_mode": "string",
        "cloud_type": "string",
        "consistent_level": "string",
        "console_url": "string",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "is_double_az": true,
        "is_multi_az": true,
        "object_type": "string",
        "order_id": "string",
        "period_num": 0,
        "period_type": "year",
        "promotion_info": "string",
        "protect_type": "string",
        "purchase_mode": "string",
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
      "cross_account": true,
      "data_encryption": {
        "cmkid": "string",
        "encrypted_algorithm": "string"
      },
      "description": "string",
      "enterprise_project_id": "string",
      "locked": true,
      "name": "string",
      "parameters": {
        "combined_order": {
          "combined_order_ecs_num": 0,
          "combined_order_id": "string",
          "combined_order_num": 0
        }
      },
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
hcloud CBR CreatePostPaidVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orders.[N].cloudServiceId
    string    云服务ID
  orders.[N].orderId
    string    订单ID
  orders.[N].subscribeResult
    integer    订购结果，1：成功；0：失败
  orders.[N].resourceId
    string    包周期资源预生成资源id。
  retCode
    integer    创建结果代码
    0：成功
  errText
    string    创建结果信息
  error_code
    string    操作错误码
    0：无错误
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errText": "success",
  "error_code": "0",
  "orders": [
    {
      "cloudServiceId": "cbr",
      "orderId": "CS2303030941NJJIW",
      "resourceId": "ef3bf6bb-1ffb-46c0-8b23-f935ded5024a",
      "subscribeResult": 1
    }
  ],
  "retCode": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
