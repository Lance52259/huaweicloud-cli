# CreateNet2CloudPhoneServer

[创建](tag:fcs)[购买](tag:hws,hws_hk,cmcc,ctc)云手机服务器，支持您复用已有的VPC网络管理云手机服务器，支持云手机服务器复用您已[创建](tag:fcs)[购买](tag:hws,hws_hk,cmcc,ctc)的共享带宽等资源。
- 请确保您使用的账号具有CPH AgencyDependencyAccess权限。
- 请确保您有足够的服务器及网络配额，配额校验不通过将导致创建失败。
[- 当前只支持按需创建。](tag:fcs)

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/cloud-phone/servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --band_width.band_width_charge_mode
    required    integer    body    云手机服务器带宽的计费方式。
    
    - 0：bandwidth, 按带宽计费
    
    - 1：traffic, 按流量计费
  --band_width.band_width_share_type
    required    integer    body    云手机服务器的带宽类型。
    
    - 0：per，独享带宽
    - 1：whole，共享带宽
  --count
    required    integer    body    [创建](tag:fcs)[购买](tag:hws,hws_hk,cmcc,ctc)的云手机服务器个数，最多可[创建](tag:fcs)[购买](tag:hws,hws_hk,cmcc,ctc)10台。
  --extend_param.charging_mode
    required    integer    body    计费类型。
    
    [- 0：包周期](tag:hws,hws_hk,cmcc,ctc)
    [- 1：按需](tag:fcs)
  --extend_param.period_num
    required    integer    body    订购周期数。
    当订购周期为月时，取值范围[1, 9]。
    当订购周期为年时，取值范围[1,10]。
  --extend_param.period_type
    required    integer    body    订购周期类型。
    - 2：月
    - 3：年
  --image_id
    required    string    body    云手机镜像ID，不超过32个字节。
  --nics.[N].subnet_id
    required    string    body    租户自定义的子网 ID，为待创建的云服务器所属的子网。
    
    需要指定tenant_vpc_id对应VPC下已创建的子网（subnet）的网络ID，UUID格式。
  --phone_model_name
    required    string    body    云手机规格，不超过64个字节。
  --server_model_name
    required    string    body    云手机服务器规格，不超过64个字节。
  --server_name
    required    string    body    云手机服务器名称，
    
    不超过60个字符，只支持英文字母、数字、汉字、下划线和中划线。
    
    批量[创建](tag:fcs)[购买](tag:hws,hws_hk,cmcc,ctc)会在服务器名称后自动添加序号，比如设置此参数为server-1，那么创建的云手机服务器名称会自动按序增加数字后缀，比如为server-1-0001。
  --tenant_vpc_id
    required    string    body    租户自定义的VPC ID，为待创建的云服务器所属的虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。
  --availability_zone
    optional    string    body    待创建云服务器所在的可用区，需要指定可用区（AZ）的名称。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  --band_width.band_width_id
    optional    string    body    云手机服务器的带宽唯一标识，选共享带宽时必选。
  --band_width.band_width_size
    optional    integer    body    云手机服务器的带宽大小，选独享带宽时必选。
  --extend_param.enterprise_project_id
    optional    string    body    企业项目ID。
    该字段不传（或传为字符串“0”），则将资源绑定给默认企业项目。
  --extend_param.is_auto_pay
    optional    integer    body    是否自动付款。默认不自动付款。
    - 1：自动付款
    - 0：不自动付款
  --extend_param.is_auto_renew
    optional    integer    body    是否自动续订。默认不自动续订。
    - 1：自动续订
    - 0：不自动续订
  --keypair_name
    optional    string    body    密钥对名称，不超过64个字节，用于云手机ADB登录。
  --nics.[N].ipv6_bandwidth.band_width_id
    optional    string    body    ipv6绑定的共享带宽ID。
  --nics.[N].ipv6_enable
    optional    boolean    body    是否支持ipv6。
    
    取值为true时，标识此网卡支持ipv6。
  --phone_count_per_ip
    optional    integer    body    多少个手机共用一个vip。默认为手机开数，表示所有手机共享1个vip。取值范围：1到手机规格开数。
  --phone_data_volume.size
    optional    integer    body    手机磁盘大小，单位GiB，取值范围[1，32768]。
  --phone_data_volume.volume_type
    optional    string    body    磁盘类型，只支持如下类型：
    - SSD
    - GPSSD
  --ports.[N].internet_accessible
    optional    string    body    为"true"则映射出公网访问（忽略大小写）。
    为其他则不映射。
  --ports.[N].listen_port
    optional    integer    body    端口号，大于等于10000，小于等于50000。
  --ports.[N].name
    optional    string    body    应用端口名称，不超过16个字节，系统关键服务名称不能使用"adb"和"vnc"。
  --property
    optional    string    body    云手机属性列表，为Json格式字符串。只可以预置有权限修改的属性。字符串长度[1,8192]。
  --public_ip.count
    optional    integer    body    Eip数量。默认为1，不需要Eip可设置为0，取值范围为0到手机IP数。
  --public_ip.eip.type
    optional    string    body    弹性公网IP的类型。
    - 5_telcom：电信
    - 5_union：联通
    - 5_bgp：全动态BGP
    - 5_sbgp：静态BGP
  --public_ip.ids.[N]
    optional    array<string>    body    指定已有的EIP进行服务器创建，当前只支持传入一个已有的EIP ID。
  --server_share_data_volume.size
    optional    integer    body    共享磁盘大小，单位GiB，取值范围[10，32768]。
  --server_share_data_volume.volume_type
    optional    string    body    磁盘类型，只支持如下类型：
      - SSD
      - GPSSD
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPH CreateNet2CloudPhoneServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH CreateNet2CloudPhoneServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "cn-east-3a",
    "band_width": {
      "band_width_charge_mode": 1,
      "band_width_id": "388a04fb-c039-42d2-91e4-077444003e25",
      "band_width_share_type": 0,
      "band_width_size": 100
    },
    "count": 1,
    "extend_param": {
      "charging_mode": 0,
      "enterprise_project_id": "0",
      "is_auto_pay": 0,
      "is_auto_renew": 0,
      "period_num": 1,
      "period_type": 2
    },
    "image_id": "20060220200717f201120a2300000e91",
    "keypair_name": "keypair",
    "nics": [
      {
        "ipv6_bandwidth": {
          "band_width_id": "388a04fb-c039-42d2-91e4-077444003e25"
        },
        "ipv6_enable": true,
        "subnet_id": "63d1b76c-eab0-45b0-904e-5d4c82259bfb"
      }
    ],
    "phone_count_per_ip": 1,
    "phone_data_volume": {
      "size": 1,
      "volume_type": "GPSSD"
    },
    "phone_model_name": "kg1.cp.c20.d64SSD.e1v1",
    "ports": [
      {
        "internet_accessible": "true",
        "listen_port": 0,
        "name": "string"
      }
    ],
    "property": "string",
    "public_ip": {
      "count": 1,
      "eip": {
        "type": "5_bgp"
      },
      "ids": [
        {}
      ]
    },
    "server_model_name": "physical.kg1.4xlarge.cp",
    "server_name": "cph-kertus-1110",
    "server_share_data_volume": {
      "size": 10,
      "volume_type": "GPSSD"
    },
    "tenant_vpc_id": "fca063f6-b942-42a8-9004-e5545f58d6a2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPH CreateNet2CloudPhoneServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  order_id
    string    订单ID，不超过64个字节。
  product_id
    string    产品ID，不超过64个字节。
  server_ids.[N]
    array<string>    服务器ID列表。
  error_msg
    string    任务错误码说明。
  error_code
    string    任务错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS1710111105S8IPB",
  "product_id": "00301-25217-0--0",
  "request_id": "1564567b8bab40f34711234cb80d8574",
  "server_ids": [
    "1234567b8bab40ffb711234cb80d0234",
    "1678567b8bab40f93711234cb80d0764"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
