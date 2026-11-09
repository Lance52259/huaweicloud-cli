# CreateDesktopOrder

创建桌面订单。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/orders/subscribe`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agency_urn
    optional    string    body    授权给Billing服务的委托URN。使用RAM共享密钥创建包周期云桌面或添加包周期磁盘时，需要传入该字段。
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0"。
  --extend_param.is_auto_pay
    optional    string    body    是否自动付款。true:自动支付; false：不自动支付;默认false。
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.address
    optional    string    body    租户指定的共享Vpc专线地址。
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    开通服务资源使用的可用分区，默认随机使用2个可用区。
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.port
    optional    integer    body    租户指定共享Vpc专线地址端口。
  --hour_package_resources.[N].create_desktops.availability_zone
    optional    string    body    可用分区。将桌面创建到指定的可用分区。
  --hour_package_resources.[N].create_desktops.buy_type
    optional    string    body    console页面购买方式。默认值为custom。
    
    - speed：快速购买。
    - custom：自定义购买。
  --hour_package_resources.[N].create_desktops.data_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --hour_package_resources.[N].create_desktops.data_volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --hour_package_resources.[N].create_desktops.data_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --hour_package_resources.[N].create_desktops.data_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --hour_package_resources.[N].create_desktops.data_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --hour_package_resources.[N].create_desktops.desktop_ips.[N]
    optional    array<string>    body    桌面指定分配的ip地址列表,最小为0，最大为100。
  --hour_package_resources.[N].create_desktops.desktop_name
    optional    string    body    搭配size使用，当size为1时代表桌面名，位数1-15，当size大于1时代表桌面名前缀，位数：1-13。
  --hour_package_resources.[N].create_desktops.desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略，如果指定了桌面名称则优先使用指定的桌面名称。
  --hour_package_resources.[N].create_desktops.desktop_type
    optional    string    body    云桌面类型。
    - DEDICATED：专属桌面，单用户。
    - SHARED: 多用户共享桌面。
  --hour_package_resources.[N].create_desktops.desktops.[N].computer_name
    optional    string    body    桌面名，桌面名必须保证唯一。桌面名称只允许输入大写字母、小写字母、中文、数字、中划线，以字母或数字开头、不能以中划线结尾，长度范围为1~15(中文字符长度为2，数字及英文字符长度为1)。
  --hour_package_resources.[N].create_desktops.desktops.[N].copy_volume_desktop_id
    optional    string    body    需要拷贝数据盘的桌面ID，如果指定了该参数，那么copy_volume_ids不能为空。
  --hour_package_resources.[N].create_desktops.desktops.[N].copy_volume_ids.[N]
    optional    array<string>    body    需要拷贝数据盘桌面的磁盘ID列表，如果指定了该参数，copy_volume_desktop_id不能为空，且磁盘必须属于该桌面。
  --hour_package_resources.[N].create_desktops.desktops.[N].desktop_name_prefix
    optional    string    body    桌面名称前缀，不指定"computer_name"时生效。
  --hour_package_resources.[N].create_desktops.desktops.[N].domain
    optional    string    body    用户所属域。
  --hour_package_resources.[N].create_desktops.desktops.[N].if_delete_old_desktop
    optional    boolean    body    是否删除按需旧桌面，值为true时，新发放桌面配置并拷贝磁盘后删除旧桌面
  --hour_package_resources.[N].create_desktops.desktops.[N].os_host_name
    optional    string    body    系统计算机名。
  --hour_package_resources.[N].create_desktops.desktops.[N].user_email
    optional    string    body    合法用户邮箱，桌面创建成功后系统会通过发送邮件的方式通知用户。
  --hour_package_resources.[N].create_desktops.desktops.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --hour_package_resources.[N].create_desktops.desktops.[N].user_name
    optional    string    body    桌面所属的用户，当桌面创建成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-32]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持32个字符。
  --hour_package_resources.[N].create_desktops.desktops.[N].user_phone
    optional    string    body    合法用户手机号。
  --hour_package_resources.[N].create_desktops.domain
    optional    string    body    桌面分配的域。
  --hour_package_resources.[N].create_desktops.eip.bandwidth_size
    optional    integer    body    带宽大小。
  --hour_package_resources.[N].create_desktops.eip.charge_mode
    optional    string    body    eip带宽计费模式
    - TRAFFIC：按流量计费。
    - BANDWIDTH：按带宽计费。
  --hour_package_resources.[N].create_desktops.eip.id
    optional    string    body    桌面绑定的EIP的id，有值时优先绑定EIP。
  --hour_package_resources.[N].create_desktops.eip.type
    optional    string    body    EIP的类型。
  --hour_package_resources.[N].create_desktops.email_notification
    optional    boolean    body    创建成功后是否发送邮件通知桌面用户，默认为true。
  --hour_package_resources.[N].create_desktops.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --hour_package_resources.[N].create_desktops.hour_package_offering_id
    optional    string    body    桌面小时包offeringID。
  --hour_package_resources.[N].create_desktops.hour_package_product_id
    optional    string    body    桌面小时包套餐ID。
  --hour_package_resources.[N].create_desktops.if_mount_old_desktop_disk
    optional    boolean    body    是否在发放新桌面时，挂载旧桌面磁盘为数据盘
  --hour_package_resources.[N].create_desktops.image_id
    optional    string    body    镜像ID，用于私有镜像创建桌面场景，配合product_id使用。
  --hour_package_resources.[N].create_desktops.image_type
    optional    string    body    镜像类型。默认值为private。
    
    - private：私有镜像。
    - gold：公共镜像。
  --hour_package_resources.[N].create_desktops.nics.[N].subnet_id
    optional    string    body    网卡对应的子网ID。
  --hour_package_resources.[N].create_desktops.ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --hour_package_resources.[N].create_desktops.product_id
    optional    string    body    套餐ID。
  --hour_package_resources.[N].create_desktops.root_volume.iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --hour_package_resources.[N].create_desktops.root_volume.kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --hour_package_resources.[N].create_desktops.root_volume.size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --hour_package_resources.[N].create_desktops.root_volume.throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --hour_package_resources.[N].create_desktops.root_volume.type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --hour_package_resources.[N].create_desktops.security_groups.[N].id
    optional    string    body    安全组ID。
  --hour_package_resources.[N].create_desktops.size
    optional    integer    body    创建不分配用户的桌面的个数，和desktops不能同时生效，搭配desktop_name使用。
  --hour_package_resources.[N].create_desktops.tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --hour_package_resources.[N].create_desktops.tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --hour_package_resources.[N].is_auto_renew
    optional    integer    body    是否自动续订。
  --hour_package_resources.[N].period_num
    optional    integer    body    订购周期数。
  --hour_package_resources.[N].period_type
    optional    integer    body    订购周期类型：2：月；3：年;必填。
  --hour_package_resources.[N].used_up_policy
    optional    string    body    时长用尽策略：  
    - SHUTDOWN_OR_HIBERNATE：自动关机/休眠。
    - PAY_PER_USE：自动按需计费。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateDesktopOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDesktopOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_urn": "string",
    "enterprise_project_id": "string",
    "extend_param": {
      "is_auto_pay": "string"
    },
    "hour_package_resources": [
      {
        "create_desktops": {
          "apply_shared_vpc_dedicated_param": {
            "address": "string",
            "availability_zone": [
              {}
            ],
            "port": 0
          },
          "availability_zone": "string",
          "buy_type": "string",
          "data_volumes": [
            {
              "iops": 0,
              "kms_id": "string",
              "size": 0,
              "throughput": 0,
              "type": "string"
            }
          ],
          "desktop_ips": [
            {}
          ],
          "desktop_name": "string",
          "desktop_name_policy_id": "string",
          "desktop_type": "DEDICATED",
          "desktops": [
            {
              "computer_name": "string",
              "copy_volume_desktop_id": "string",
              "copy_volume_ids": [
                {}
              ],
              "desktop_name_prefix": "string",
              "domain": "string",
              "if_delete_old_desktop": true,
              "os_host_name": "string",
              "user_email": "string",
              "user_group": "string",
              "user_name": "string",
              "user_phone": "string"
            }
          ],
          "domain": "string",
          "eip": {
            "bandwidth_size": 0,
            "charge_mode": "TRAFFIC",
            "id": "string",
            "type": "string"
          },
          "email_notification": true,
          "enterprise_project_id": "string",
          "hour_package_offering_id": "string",
          "hour_package_product_id": "string",
          "if_mount_old_desktop_disk": true,
          "image_id": "string",
          "image_type": "string",
          "nics": [
            {
              "subnet_id": "string"
            }
          ],
          "ou_name": "string",
          "product_id": "string",
          "root_volume": {
            "iops": 0,
            "kms_id": "string",
            "size": 0,
            "throughput": 0,
            "type": "string"
          },
          "security_groups": [
            {
              "id": "string"
            }
          ],
          "size": 0,
          "tags": [
            {
              "key": "string",
              "value": "string"
            }
          ]
        },
        "is_auto_renew": 0,
        "period_num": 0,
        "period_type": 0,
        "used_up_policy": "SHUTDOWN_OR_HIBERNATE"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateDesktopOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，下单成功时返回订单ID。
  job_id
    string    任务id，下单成功时返回的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
