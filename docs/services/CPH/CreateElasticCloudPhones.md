# CreateElasticCloudPhones

购买弹性云手机实例

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/elastic-cloud-phones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --count
    required    integer    body    购买的弹性云手机实例个数，一次最多可购买200台。
    最低起定量要求100台，即客户已持有的数量+本次购买的数量>=100。
  --data_volume.size
    required    integer    body    单位GB, 磁盘大小，取值范围[11,512]
  --data_volume.volume_type
    required    string    body    磁盘类型，只支持如下类型： - GPSSD
  --image_id
    required    string    body    弹性云手机实例镜像ID，不超过36个字节。
  --keypair_name
    required    string    body    密钥对名称，不超过64个字节，用于连接云手机实例。
  --model_name
    required    string    body    弹性云手机实例规格，不超过64个字节。
  --name
    required    string    body    弹性云手机实例名称 不超过60个字符，只支持英文字母、数字、汉字、下划线和中划线。
  --nics.[N].subnet_id
    required    string    body    租户自定义的子网 ID，为待创建的云手机实例所属的子网。 需要指定VPC下已创建的子网（subnet）的网络ID，UUID格式。
  --availability_zone
    optional    string    body    待创建云手机实例所在的可用区，需要指定可用区（AZ）的名称
  --enterprise_project_id
    optional    string    body    企业项目ID。 该字段不传（或传为字符串“0”），则将资源绑定给默认企业项目。
  --market_options.charging_mode
    optional    string    body    计费模式。 功能说明：付费方式 取值范围： prePaid-预付费，即包年包月。
  --market_options.prepaid_options.auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。 true：是（自动支付） false：否（需要客户手动支付） 说明： chargingMode为prePaid时生效，不传该字段时默认为客户手动支付。
  --market_options.prepaid_options.auto_renew
    optional    boolean    body    是否自动续订。 true：自动续订 false：不自动续订 说明： chargingMode为prePaid时生效，不传该字段时默认为不自动续订。
  --market_options.prepaid_options.period_num
    optional    integer    body    订购周期数 当订购周期为月时，取值范围[1, 9]。 当订购周期为年时，取值范围[1,10]
  --market_options.prepaid_options.period_type
    optional    string    body    订购周期类型。 取值范围： month-月 year-年 说明： chargingMode为prePaid时生效且为必选值。
  --nics.[N].ipv6_bandwidth_id
    optional    string    body    ipv6绑定的共享带宽ID。
  --nics.[N].ipv6_enable
    optional    boolean    body    是否支持ipv6，默认不支持ipv6。 false：不支持ipv6 true：支持ipv6
  --public_ip.bandwidth.charging_mode
    optional    string    body    带宽计费方式，独享带宽时必选。取值范围： - "bandwidth", 按带宽计费 - "traffic", 按流量计费
  --public_ip.bandwidth.id
    optional    string    body    带宽唯一标识，选共享带宽时必选。
  --public_ip.bandwidth.share_type
    optional    string    body    带宽的共享类型。 共享类型枚举：PER，表示独享。WHOLE，表示共享。
  --public_ip.bandwidth.size
    optional    integer    body    带宽大小，选独享带宽时必选。
  --public_ip.id
    optional    string    body    指定已有的EIP进行弹性实例创建。
  --public_ip.type
    optional    string    body    配置实例自动分配弹性IP时，创建弹性公网IP的类型。 例如： 5_telcom：电信 5_union：联通 5_bgp：全动态BGP 5_sbgp：静态BGP
  --security_group_ids.[N]
    optional    array<string>    body    弹性云手机实例对应的安全组ID列表。 约束：当该值指定为空时，默认给云服务器绑定default安全组；一台云手机最多可以绑定5个安全组。
  --tags.[N].key
    optional    string    body    键。 最大长度127个unicode字符。不能为空，可以包含任意语种字母、数字、空格和"_"，"."，":"，"+"，"-"，"@"，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    值。 每个值最大长度255个unicode字符。可以为空字符串，可以包含任意语种字母、数字、空格和"_"，"."，":"，"+"，"-"，"@"，但首尾不能含有空格。
```

## 请求示例

1. 执行 `hcloud CPH CreateElasticCloudPhones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH CreateElasticCloudPhones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone": "value",
    "count": 1,
    "data_volume": {
      "size": 1,
      "volume_type": "value"
    },
    "enterprise_project_id": "value",
    "image_id": "value",
    "keypair_name": "value",
    "market_options": {
      "charging_mode": "value",
      "prepaid_options": {
        "auto_pay": true,
        "auto_renew": true,
        "period_num": 1,
        "period_type": "value"
      }
    },
    "model_name": "value",
    "name": "value",
    "nics": [
      {
        "ipv6_bandwidth_id": "value",
        "ipv6_enable": true,
        "subnet_id": "value"
      }
    ],
    "public_ip": {
      "bandwidth": {
        "charging_mode": "value",
        "id": "value",
        "share_type": "value",
        "size": 1
      },
      "id": "value",
      "type": "value"
    },
    "security_group_ids": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH CreateElasticCloudPhones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  order_id
    string    订单ID，不超过64个字节。
  elastic_cloud_phone_ids.[N]
    array<string>    弹性云手机实例ID列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elastic_cloud_phone_ids": [
    "ad37e9e0-6789-4f0f-9821-688f826459ab",
    "6a1cd800-2702-4f53-9bde-d8c4944e7fea"
  ],
  "order_id": "CS1710111105S8IPB",
  "request_id": "1564567b8bab40f34711234cb80d8574"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
