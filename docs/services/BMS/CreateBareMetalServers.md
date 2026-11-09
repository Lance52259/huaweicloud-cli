# CreateBareMetalServers

创建一台或多台裸金属服务器,裸金属服务器的登录鉴权方式包括两种：密钥对、密码。为安全起见，推荐使用密钥对方式

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/baremetalservers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server.availability_zone
    required    string    body    裸金属服务器对应可用区信息，需要指定可用区（AZ）的名称。请参考地区和终端节点获取。
  --server.flavorRef
    required    string    body    裸金属服务器使用的规格ID，格式为physical.x.x。规格ID可以从裸金属服务器控制台获取，也可以通过查询规格详情和规格扩展信息列表API查询。 说明：裸金属服务器规格与镜像间的约束关系请参见裸金属服务器类型与支持的操作系统版本。对于physical.x.x.hba类型的规格，申请的租户只能是DeC租户，且只能挂载DESS卷。
  --server.imageRef
    required    string    body    裸金属服务器使用的镜像ID或者镜像资源的URL。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。镜像ID可以从镜像服务控制台获取，或者参考《镜像服务API参考》的“查询镜像列表”章节查询。在使用“查询镜像列表”API查询时，可以添加过滤字段“?virtual_env_type=Ironic”来筛选裸金属服务器镜像。
  --server.metadata.op_svc_userid
    required    string    body    用户ID（登录管理控制台，进入我的凭证，即可看到“用户ID”）。
  --server.name
    required    string    body    裸金属服务器名称。取值范围：只能由中文字符、英文字母（a~z，A~Z）、数字（0~9）、下划线（_）、中划线（-）、点（.）组成，且长度为[1-63]个字符。创建的裸金属服务器数量大于1时，为区分不同裸金属服务器，创建过程中系统会自动在名称后加“-0000”的类似标记。故此时名称的长度为[1-58]个字符。
  --server.nics.[N].subnet_id
    required    string    body    裸金属服务器网卡所在的子网信息。需要指定vpcid对应VPC下已创建的子网（subnet）的网络ID（network_id），UUID格式。子网（subnet）的网络ID（network_id）可以从虚拟私有云控制台或者参考《虚拟私有云API参考》的“查询子网列表”章节获取。
  --server.vpcid
    required    string    body    创建裸金属服务器所属虚拟私有云（VPC），需要指定已有VPC的ID，UUID格式。VPC的ID可以从网络控制台或者参考《虚拟私有云API参考》的“查询VPC”。
  --server.adminPass
    optional    string    body    如果需要使用密码方式登录裸金属服务器，可使用adminPass字段指定裸金属服务器管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。密码复杂度要求：长度为8-26位。密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。Linux系统密码不能包含用户名或用户名的逆序。Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
  --server.count
    optional    integer    body    创建裸金属服务器的数量。约束：不传该字段时默认取值为1。租户的配额足够时，最大值为100。
  --server.data_volumes.[N].cluster_id
    optional    string    body    裸金属服务器数据盘对应的存储池ID。 说明：使用专属分布式存储时需要该字段。存储池ID可以从管理控制台或者参考《专属分布式存储API参考》的“获取专属分布式存储池详情列表”章节获取。
  --server.data_volumes.[N].cluster_type
    optional    string    body    裸金属服务器数据盘对应的磁盘存储类型。磁盘存储类型枚举值：DSS（专属分布式存储）。 说明：使用专属分布式存储时需要该字段。存储池类型可以从管理控制台或者参考《专属分布式存储API参考》的“获取专属分布式存储池详情列表”章节获取。
  --server.data_volumes.[N].metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --server.data_volumes.[N].metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --server.data_volumes.[N].shareable
    optional    boolean    body    是否为共享磁盘。true为共享盘，false为普通云硬盘
  --server.data_volumes.[N].size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[10-32768]。
  --server.data_volumes.[N].volumetype
    optional    string    body    裸金属服务器系统盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。SATA：普通IO磁盘类型SAS：高IO磁盘类型SSD：超高IO磁盘类型约束：在专属云中申请裸金属服务器时，须使用专属企业存储，此时该字段前缀必须是DESS_ 。枚举值如下：DESS_SAS_ISCSI：普通I/O企业存储DESS_SAS_FC：普通I/O企业存储（低延时）DESS_MIX_ISCSI：高I/O企业存储DESS_MIX_FC：高I/O企业存储（低延时）DESS_SSD_ISCSI：超高I/O企业存储DESS_SSD_FC：超高I/O企业存储（低延时）所有用户，包年包月场景下，不能挂载DESS卷。 说明：企业存储支持的存储类型说明可以从管理控制台或参考《专属企业存储服务用户指南》的“申请专属企业存储”“申请专属企业存储”章节获取。
  --server.extendparam.chargingMode
    optional    string    body    计费模式。取值范围：prePaid：预付费，即包年包月; postPaid-后付费，即按需付费。默认值是prePaid。
  --server.extendparam.enterprise_project_id
    optional    string    body    企业项目ID。该字段不传（或传为字符串“0”），则将资源绑定给默认企业项目。 说明：关于企业项目ID的获取及企业项目特性的详细信息，请参见《企业管理API参考》。
  --server.extendparam.isAutoPay
    optional    string    body    下单订购后，是否自动从客户的帐户中支付，而不需要客户手动去支付。true：是（自动支付）false：否（需要客户手动支付） 说明：chargingMode为prePaid时生效，不指定该参数或者该参数值为空时默认为客户手动支付。
  --server.extendparam.isAutoRenew
    optional    string    body    是否自动续订。true：自动续订false：不自动续订 说明：chargingMode为prePaid时生效，不指定该参数或者该参数值为空时默认为不自动续订。
  --server.extendparam.periodNum
    optional    integer    body    订购周期数。取值范围：periodType=month（周期类型为月）时，取值为[1-9]。periodType=year（周期类型为年）时，取值为1。 说明：chargingMode为prePaid时生效，且为必选值。
  --server.extendparam.periodType
    optional    string    body    订购周期类型。取值范围：month：月year：年 说明：chargingMode为prePaid时生效，且为必选值。
  --server.extendparam.regionID
    optional    string    body    裸金属服务器所在区域ID。请参考地区和终端节点获取。
  --server.key_name
    optional    string    body    扩展属性，指定密钥的名称。如果需要使用SSH密钥方式登录裸金属服务器，请指定已有密钥的名称。密钥可以通过7.10.3-创建和导入SSH密钥（OpenStack原生）API创建，或者使用7.10.1-查询SSH密钥列表（OpenStack原生）API查询已有的密钥。约束：当key_name和user_data同时指定时，user_data只能用做用户数据注入。Windows裸金属服务器登录时，首先需要将密钥解析为密码，然后通过远程登录工具进行登录。具体请参见“MSTSC密码方式登录”“MSTSC密码方式登录”。
  --server.metadata.BYOL
    optional    string    body    否自带许可，取值“true”或“false”。
  --server.metadata.admin_pass
    optional    string    body    以Windows镜像创建的裸金属服务器Administrator用户的密码，示例：cloud.1234。密码复杂度要求：长度为8-26位。密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
  --server.metadata.agency_name
    optional    string    body    委托的名称。委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以作为其他租户访问此裸金属服务器的临时凭证。 说明:委托获取、更新请参考如下步骤：使用IAM服务提供的查询委托列表，获取有效可用的委托名称。使用更新裸金属服务器元数据接口，更新metadata中agency_name字段为新的委托名称。
  --server.metadata_options.http_endpoint
    optional    string    body    是否禁用IMDS服务。
  --server.metadata_options.http_tokens
    optional    string    body    是否要求携带token。
  --server.nics.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    IP地址
    不支持0.0.0.0/0
    如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  --server.nics.[N].allowed_address_pairs.[N].mac_address
    optional    string    body    MAC地址
  --server.nics.[N].ip_address
    optional    string    body    创建裸金属服务器网卡的IP地址，IPv4格式,约束：不填或空字符串，默认在网络（network）对应的子网中自动分配一个未使用的IP作网卡的IP地址。若指定IP地址，该IP地址必须在网络（network）对应的子网的网段内，且未被使用。
  --server.publicip.eip.bandwidth.chargemode
    optional    string    body    带宽的计费类型。取值为：traffic（按流量计费）、bandwidth（按带宽计费）未传该字段，表示按带宽计费。字段值为空，表示按带宽计费。 说明：如果sharetype是WHOLE并且id有值，仅支持按带宽计费，该参数会忽略。
  --server.publicip.eip.bandwidth.id
    optional    string    body    共享带宽ID。创建WHOLE类型带宽的弹性公网IP时可以指定之前的共享带宽创建。共享带宽的使用限制请参见“共享带宽简介”。 说明：当创建WHOLE类型的带宽时，该字段必选。
  --server.publicip.eip.bandwidth.name
    optional    string    body    带宽名称
  --server.publicip.eip.bandwidth.sharetype
    optional    string    body    带宽的共享类型。共享类型枚举：PER，表示独享；WHOLE，表示共享
  --server.publicip.eip.bandwidth.size
    optional    integer    body    取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各Region配置为准，请参见管理控制台对应页面显示）。功能说明：带宽大小。共享带宽的大小有最小值限制，默认为5M。 说明：如果传入的参数为小数（如10.2）或者字符类型（如10），会自动强制转换为整数。带宽小于300Mbit/s时，步长支持1Mbit/s；带宽为300Mbit/s~1000Mbit/s时，步长支持50Mbit/s；带宽为1000Mbit/s~2000Mbit/s时，步长支持1000Mbit/s。如果sharetype是PER，该参数必选；如果sharetype是WHOLE并且id有值，该参数会忽略。
  --server.publicip.eip.extendparam.chargingMode
    optional    string    body    弹性公网IP的计费模式。若带宽计费类型为bandwidth，则支持prePaid和postPaid；若带宽计费类型为traffic，仅支持postPaid。取值范围：prePaid：预付费，即包年包月postPaid：后付费，即按需付费 说明：如果bandwidth对象中sharetype是WHOLE且id有值，弹性公网IP只能创建为按需付费的，故该参数传参“prePaid”无效。
  --server.publicip.eip.iptype
    optional    string    body    弹性公网IP地址类型。类型枚举值：5_bgp、5_sbgp详情请参见《虚拟私有云API参考》申请弹性公网IP章节的publicip字段说明。
  --server.publicip.id
    optional    string    body    创建裸金属服务器分配已有弹性公网IP时，分配的弹性公网IP的ID，UUID格式。弹性公网IP的ID可以从网络控制台或者参考《虚拟私有云API参考》的“查询弹性公网IP列表”章节获取。约束：只能分配状态（status）为DOWN的弹性公网IP。批量创建裸金属服务器时，不能使用已有弹性公网IP，即不支持此参数。
  --server.root_volume.cluster_id
    optional    string    body    裸金属服务器系统盘对应的存储池的ID。 说明：使用专属分布式存储时需要该字段。存储池ID可以从管理控制台或者参考《专属分布式存储API参考》的“获取专属分布式存储池详情列表”章节获取。
  --server.root_volume.cluster_type
    optional    string    body    裸金属服务器系统盘对应的磁盘存储类型。磁盘存储类型枚举值：DSS（专属分布式存储）。 说明：使用专属分布式存储时需要该字段。存储池类型可以从管理控制台或者参考《专属分布式存储API参考》的“获取专属分布式存储池详情列表”章节获取。
  --server.root_volume.metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --server.root_volume.metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --server.root_volume.size
    optional    integer    body    系统盘大小，容量单位为GB，输入大小范围为[40-1024]。约束：系统盘大小取值应不小于镜像中系统盘的最小值（min_disk属性）。
  --server.root_volume.volumetype
    optional    string    body    裸金属服务器系统盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。SATA：普通IO磁盘类型SAS：高IO磁盘类型SSD：超高IO磁盘类型
  --server.schedulerHints.dec_baremetal
    optional    string    body    是否在专属云中创建裸金属服务器，参数值为share或dedicate。约束：该值不传时默认为share。在专属云中创建裸金属服务器时，必须指定该字段为dedicate。
  --server.security_groups.[N].id
    optional    string    body    裸金属服务器对应的安全组ID，对创建裸金属服务器中配置的所有网卡生效。当该参数未指定时默认给裸金属服务器绑定default安全组。当该参数传值（UUID格式）时需要指定已有安全组的ID。获取已有安全组的方法请参见《虚拟私有云API参考》的“查询安全组列表”章节。
  --server.server_tags.[N].key
    optional    string    body    键。最大长度36个unicode字符。key不能为空。不能包含非打印字符ASCII（0-31），以及特殊字符同一资源的key值不能重复。
  --server.server_tags.[N].value
    optional    string    body    值。每个值最大长度43个unicode字符，可以为空字符串。不能包含非打印字符ASCII（0-31），以及特殊字符
  --server.user_data
    optional    string    body    创建裸金属服务器过程中待注入的用户数据。支持注入文本、文本文件或gzip文件。约束：注入内容，需要进行base64格式编码。注入内容（编码之前的内容）最大长度32KB。当key_name没有指定时，user_data注入的数据默认为裸金属服务器root帐户的登录密码。创建密码方式鉴权的Linux裸金属服务器时为必填项，为root用户注入自定义初始化密码。建议密码复杂度如下：长度为8-26位。密码至少必须包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。示例：使用明文密码（存在安全风险），以密码cloud.1234为例：#!/bin/bash echo 'root:Cloud.1234' | chpasswd ;使用密码：#!/bin/bash echo 'root:$6$V6azyeLwcD3CHlpY$BN3VVq18fmCkj66B4zdHLWevqcxlig' | chpasswd -e其中，$6$V6azyeLwcD3CHlpY$BN3VVq18fmCkj66B4zdHLWevqcxlig为密文密码
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BMS CreateBareMetalServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS CreateBareMetalServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "server": {
      "adminPass": "string",
      "availability_zone": "string",
      "count": 0,
      "data_volumes": [
        {
          "cluster_id": "string",
          "cluster_type": "DSS",
          "metadata": {
            "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
            "__system__encrypted": "0"
          },
          "shareable": true,
          "size": 0,
          "volumetype": "GPSSD"
        }
      ],
      "extendparam": {
        "chargingMode": "prePaid",
        "enterprise_project_id": "string",
        "isAutoPay": "string",
        "isAutoRenew": "string",
        "periodNum": 0,
        "periodType": "month",
        "regionID": "string"
      },
      "flavorRef": "string",
      "imageRef": "string",
      "key_name": "string",
      "metadata": {
        "BYOL": "string",
        "admin_pass": "string",
        "agency_name": "string",
        "op_svc_userid": "string"
      },
      "metadata_options": {
        "http_endpoint": "enabled",
        "http_tokens": "optional"
      },
      "name": "string",
      "nics": [
        {
          "allowed_address_pairs": [
            {
              "ip_address": "string",
              "mac_address": "string"
            }
          ],
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "publicip": {
        "eip": {
          "bandwidth": {
            "chargemode": "traffic",
            "id": "string",
            "name": "string",
            "sharetype": "PER",
            "size": 0
          },
          "extendparam": {
            "chargingMode": "prePaid"
          },
          "iptype": "5_bgp"
        },
        "id": "string"
      },
      "root_volume": {
        "cluster_id": "string",
        "cluster_type": "DSS",
        "metadata": {
          "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
          "__system__encrypted": "0"
        },
        "size": 0,
        "volumetype": "GPSSD"
      },
      "schedulerHints": {
        "dec_baremetal": "share"
      },
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "server_tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "user_data": "string",
      "vpcid": "string"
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
hcloud BMS CreateBareMetalServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS18020810083A4GP"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
