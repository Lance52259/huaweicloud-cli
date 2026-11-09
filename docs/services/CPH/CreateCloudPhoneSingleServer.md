# CreateCloudPhoneSingleServer

该接口创建的服务器仅包含服务器和服务器的镜像，不包含云手机实例和镜像等内容。若需创建包含云手机实例的服务器，请使用创建云手机服务器接口。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v2.1/{{project_id}}/cloud-phone/servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --count
    required    integer    body    购买的云手机裸服务器个数，最多可购买10台。
  --keypair_name
    required    string    body    指定登录云手机裸服务器已有密钥的名称。
  --nics.[N].subnet_id
    required    string    body    租户自定义的子网 ID，为待创建的云手机裸服务器所属的子网。 需要指定vpc_id对应VPC下已创建的子网（subnet）的网络ID，UUID格式
  --order_param.charging_mode
    required    integer    body    计费类型。 0：包周期
  --order_param.period_num
    required    integer    body    订购周期数。 当订购周期为月时，取值范围[1, 9]。 当订购周期为年时，取值范围[1,10]。
  --order_param.period_type
    required    integer    body    订购周期类型。 2：月 3：年
  --public_ip.band_width.band_width_charge_mode
    required    integer    body    云手机服务器带宽的计费方式。 0：bandwidth, 按带宽计费 1：traffic, 按流量计费
  --public_ip.band_width.band_width_share_type
    required    integer    body    云手机服务器的带宽类型。 0：per，独享带宽 1：whole，共享带宽
  --server_model_name
    required    string    body    云手机裸服务器规格名称。
  --server_name
    required    string    body    云手机裸服务器名称，不超过60个字符，只支持英文字母、数字、汉字、下划线和中划线。批量购买会在云手机裸服务器名称后自动添加序号，比如设置此参数为server-1，那么创建的云手机裸服务器名称会自动按序增加数字后缀，比如为server-1-0001。
  --availability_zone
    optional    string    body    待创建云手机裸服务器所在的可用区（AZ）的名称。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  --data_volume.count
    optional    integer    body    数据盘数量，默认值为1
  --data_volume.size
    optional    integer    body    数据盘大小，单位GiB，取值范围[1，32768]
  --data_volume.volume_type
    optional    string    body    数据盘类型，只支持如下类型： SSD GPSSD
  --enterprise_project_id
    optional    string    body    企业项目ID。 该字段不传（或传为字符串“0”），则将资源绑定给默认企业项目。
  --image_id
    optional    string    body    云手机裸服务器镜像ID，不超过36个字节。未指定时使用默认云手机裸服务器镜像。
  --nics.[N].ipv6_band_width_id
    optional    string    body    ipv6绑定的共享带宽ID。
  --nics.[N].ipv6_enable
    optional    boolean    body    是否支持ipv6，默认不支持ipv6。 false：不支持ipv6 true：支持ipv6
  --order_param.is_auto_pay
    optional    integer    body    是否自动付款。默认不自动付款。 0：不自动付款 1：自动付款
  --order_param.is_auto_renew
    optional    integer    body    是否自动续订。默认不自动续订。 0：不自动续订 1：自动续订
  --public_ip.band_width.band_width_id
    optional    string    body    云手机服务器的带宽唯一标识，选共享带宽时必选。
  --public_ip.band_width.band_width_size
    optional    integer    body    云手机服务器的带宽大小，选独享带宽时必选。
  --public_ip.count
    optional    integer    body    Eip数量。默认为0。取值范围为【0,1】
  --public_ip.ids.[N]
    optional    array<string>    body    指定已有的EIP进行云手机裸服务器创建，当前只支持传入一个已有的EIP ID。指定EIP后public_ip结构体中count字段和type字段不生效。
  --public_ip.type
    optional    string    body    弹性公网IP的类型。 例如： 5_telcom：电信 5_union：联通 5_bgp：全动态BGP 5_sbgp：静态BGP
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPH CreateCloudPhoneSingleServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH CreateCloudPhoneSingleServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "string",
    "count": 1,
    "data_volume": {
      "count": 0,
      "size": 0,
      "volume_type": "string"
    },
    "enterprise_project_id": "string",
    "image_id": "string",
    "keypair_name": "string",
    "nics": [
      {
        "ipv6_band_width_id": "string",
        "ipv6_enable": true,
        "subnet_id": "f1cbfc37-eb42-4357-a0ec-9e4f11950908"
      }
    ],
    "order_param": {
      "charging_mode": 0,
      "is_auto_pay": 0,
      "is_auto_renew": 0,
      "period_num": 1,
      "period_type": 2
    },
    "public_ip": {
      "band_width": {
        "band_width_charge_mode": 0,
        "band_width_id": "string",
        "band_width_share_type": 0,
        "band_width_size": 0
      },
      "count": 0,
      "ids": [
        {}
      ],
      "type": "string"
    },
    "server_model_name": "physical.kg1.4xlarge.cp",
    "server_name": "cph-kertus-1110"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPH CreateCloudPhoneSingleServer --cli-profile=profileName --cli-jsonInput=request.json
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
