# CreateInstance

用户可以调用此接口创建一个设备接入实例。支持的实例规格请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。
[接口约束：
- 请保证账户余额充足，此接口无法使用优惠券支付，在创建包年/包月实例时，若余额不足会创建一个待支付订单。
- 若想使用优惠券，请将请求中的is_auto_pay字段设置为false，参考[支付包年/包月产品订单](https://support.huaweicloud.com/api-bpconsole/api_order_00016.html#section0)进行支付，或者在华为云官网页面使用优惠券进行支付。
- 如果您需要退订包年/包月资源，请参考[退订包年/包月资源](https://support.huaweicloud.com/api-bpconsole/api_order_00019.html)。](tag:hws)


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/iotda-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_info.charge_mode
    required    string    body    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  --flavor.type
    required    string    body    **参数说明**：待创建设备接入实例的规格名称。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)中的规格编码。
  --instance_type
    required    string    body    **参数说明**：创建的实例类型。实例类型说明参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。
    **取值范围**：
    - standard：标准版实例
    - enterprise：企业版实例
  --name
    required    string    body    **参数说明**：实例名称
    **取值范围**：由中文字符，英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
  --additional_params.ciphering_algorithm
    optional    string    body    **参数说明**：实例支持的加密算法。
    **取值范围**：
    - COMMON_ALGORITHM: 通用加密算法（支持RSA，SHA256等国际通用的密码算法）
    - SM_ALGORITHM: 支持SM系列商密算法（支持SM2，SM3，SM4等国密算法）
  --additional_params.port_info.app_amqps_port
    optional    integer    body    **参数说明**：应用接入AMQP协议端口, 默认值：5671。
  --additional_params.port_info.app_https_port
    optional    integer    body    **参数说明**：应用接入HTTPS协议端口，默认值：443。
  --additional_params.port_info.app_mqtts_port
    optional    integer    body    **参数说明**：应用接入MQTTS协议端口, 默认值：8883。
  --additional_params.port_info.device_coap_port
    optional    integer    body    **参数说明**：设备接入COAP协议端口, 默认值：5683。
  --additional_params.port_info.device_coaps_port
    optional    integer    body    **参数说明**：设备接入COAPS协议端口, 默认值：5684。
  --additional_params.port_info.device_https_port
    optional    integer    body    **参数说明**：设备接入HTTPS协议端口, 默认值：443。
  --additional_params.port_info.device_mqtt_port
    optional    integer    body    **参数说明**：设备接入MQTT协议端口, 默认值：1883。
  --additional_params.port_info.device_mqtts_port
    optional    integer    body    **参数说明**：设备接入MQTTS协议端口, 默认值：8883。
  --additional_params.security_group_id
    optional    string    body    **参数说明**：企业版实例的安全组ID。请确保所选安全组已放通22端口（Linux SSH登录），3389端口（Windows远程登录）和ICMP协议（Ping）。
  --additional_params.smn_topic_urn
    optional    string    body    **参数说明**：SMN的topic urn, 当企业版实例创建成功时，平台将通过该topic发送通知。
  --additional_params.subnet_id
    optional    string    body    **参数说明**：企业版实例的子网ID。
  --additional_params.vpc_id
    optional    string    body    **参数说明**：企业版实例的VPCID。
  --charge_info.is_auto_pay
    optional    boolean    body    **参数说明**：创建包年/包月实例时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **取值范围**：true - 自动支付，从账户余额自动扣费; false - 默认值，只提交订单不支付。[需要客户参考[支付包年/包月产品订单](https://support.huaweicloud.com/api-bpconsole/api_order_00016.html#section0)进行支付，或者在华为云官网页面使用进行支付。](tag:hws)
  --charge_info.is_auto_renew
    optional    boolean    body    **参数说明**：创建包年/包月实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **取值范围**：
    - true：自动续订
    - false：默认值，不自动续订
  --charge_info.period_num
    optional    integer    body    **参数说明**：订购设备接入实例的周期数。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：period_type=month（周期类型为月）时，取值为[1，9]；period_type=year（周期类型为年）时，取值为[1，3]"。
  --charge_info.period_type
    optional    string    body    **参数说明**：订购设备接入实例的周期类型（包年、包月等）。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：
    - month：包月
    - year：包年
  --charge_info.promotion_infos
    optional    string    body    **参数说明**：促销信息。
  --description
    optional    string    body    **参数说明**：设备接入实例的描述信息。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_，,.。、&-等字符的组合
  --enterprise_project_id
    optional    string    body    **参数说明**：企业项目Id。此字段填写明确的企业项目Id或者0(表示默认企业项目Id)时支持企业项目特性。可以企业项目管理服务中获取。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  --flavor.size
    optional    integer    body    **参数说明**：待创建设备接入标准版实例的单元数量。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。当instance_type是standard时，该参数必填。
  --tags.[N].key
    optional    string    body    **参数说明**：标签键，标签的键可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@，首尾不能有空格字符。
  --tags.[N].value
    optional    string    body    **参数说明**：标签值，可为空字符串和null，标签的值可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDM CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDM CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "additional_params": {
      "ciphering_algorithm": "COMMON_ALGORITHM",
      "port_info": {
        "app_amqps_port": 5671,
        "app_https_port": 443,
        "app_mqtts_port": 8883,
        "device_coap_port": 5683,
        "device_coaps_port": 5684,
        "device_https_port": 443,
        "device_mqtt_port": 1883,
        "device_mqtts_port": 8883
      },
      "security_group_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
      "smn_topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ebcd:test_topic_v1",
      "subnet_id": "d22e47e9-cfad-4254-8a29-d2a56a076",
      "vpc_id": "d22e47e9-cfad-4254-8a29-d2a56a076811"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": "true",
      "is_auto_renew": "true",
      "period_num": 1,
      "period_type": "year",
      "promotion_infos": "string"
    },
    "description": "IoTDA instance for test.",
    "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
    "flavor": {
      "size": 1,
      "type": "iotda.standard.s1"
    },
    "instance_type": "standard",
    "name": "iotda_instance",
    "tags": [
      {
        "key": "PRO",
        "value": "yes"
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
hcloud IoTDM CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_type
    string    **参数说明**：实例类型。
    **取值范围**：
    - standard：标准版实例
    - enterprise：企业版实例
  instance_id
    string    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  name
    string    **参数说明**：实例名称
    **取值范围**：由中文字符，英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
  flavor.type
    string    **参数说明**：待创建设备接入实例的规格名称。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)中的规格编码。
  flavor.size
    integer    **参数说明**：待创建设备接入标准版实例的单元数量。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。当instance_type是standard时，该参数必填。
  status
    string    **参数说明**：实例状态。
    **取值范围**：
    - CREATING：实例正在创建
    - ACTIVE：实例正常
    - FROZEN：实例冻结
    - TRADING: 实例正在进行交易
    - MODIFYING：实例正在变更规格
    - MODIFY_FAILED: 实例变更失败
    - FAILED：实例创建失败
  charge_info.charge_mode
    string    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  charge_info.period_type
    string    **参数说明**：订购设备接入实例的周期类型（包年、包月等）。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：
    - month：包月
    - year：包年
  charge_info.period_num
    integer    **参数说明**：订购设备接入实例的周期数。charge_mode为prePaid时生效，且为必选值。
    **取值范围**：period_type=month（周期类型为月）时，取值为[1，9]；period_type=year（周期类型为年）时，取值为[1，3]"。
  charge_info.is_auto_renew
    boolean    **参数说明**：创建包年/包月实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    **取值范围**：
    - true：自动续订
    - false：默认值，不自动续订
  charge_info.is_auto_pay
    boolean    **参数说明**：创建包年/包月实例时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    **取值范围**：true - 自动支付，从账户余额自动扣费; false - 默认值，只提交订单不支付。[需要客户参考[支付包年/包月产品订单](https://support.huaweicloud.com/api-bpconsole/api_order_00016.html#section0)进行支付，或者在华为云官网页面使用进行支付。](tag:hws)
  charge_info.promotion_infos
    string    **参数说明**：促销信息。
  description
    string    **参数说明**：设备接入实例的描述信息。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_，,.。、&-等字符的组合。
  enterprise_project_id
    string    **参数说明**：企业项目Id。
  tags.[N].key
    string    **参数说明**：标签键，标签的键可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@，首尾不能有空格字符。
  tags.[N].value
    string    **参数说明**：标签值，可为空字符串和null，标签的值可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@。
  order_id
    string    **参数说明**：订单号，创建包年包月实例时返回该参数。[查看订单详情请参考[查询订单详情](https://support.huaweicloud.com/api-bpconsole/zh-cn_topic_0075746564.html)。](tag:hws)
  additional_params.vpc_id
    string    **参数说明**：企业版实例的VPCID。
  additional_params.subnet_id
    string    **参数说明**：企业版实例的子网ID。
  additional_params.security_group_id
    string    **参数说明**：企业版实例的安全组ID。请确保所选安全组已放通22端口（Linux SSH登录），3389端口（Windows远程登录）和ICMP协议（Ping）。
  additional_params.smn_topic_urn
    string    **参数说明**：SMN的topic urn, 当企业版实例创建成功时，平台将通过该topic发送通知。
  additional_params.ciphering_algorithm
    string    **参数说明**：实例支持的加密算法。
    **取值范围**：
    - COMMON_ALGORITHM: 通用加密算法（支持RSA，SHA256等国际通用的密码算法）
    - SM_ALGORITHM: 支持SM系列商密算法（支持SM2，SM3，SM4等国密算法）
  additional_params.port_info.app_https_port
    integer    **参数说明**：应用接入HTTPS协议端口，默认值：443。
  additional_params.port_info.app_amqps_port
    integer    **参数说明**：应用接入AMQP协议端口, 默认值：5671。
  additional_params.port_info.app_mqtts_port
    integer    **参数说明**：应用接入MQTTS协议端口, 默认值：8883。
  additional_params.port_info.device_coap_port
    integer    **参数说明**：设备接入COAP协议端口, 默认值：5683。
  additional_params.port_info.device_coaps_port
    integer    **参数说明**：设备接入COAPS协议端口, 默认值：5684。
  additional_params.port_info.device_mqtt_port
    integer    **参数说明**：设备接入MQTT协议端口, 默认值：1883。
  additional_params.port_info.device_mqtts_port
    integer    **参数说明**：设备接入MQTTS协议端口, 默认值：8883。
  additional_params.port_info.device_https_port
    integer    **参数说明**：设备接入HTTPS协议端口, 默认值：443。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "additional_params": null,
  "charge_info": {
    "charge_mode": "prePaid",
    "is_auto_pay": false,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "year"
  },
  "description": "IoTDA instance for production.",
  "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
  "flavor": {
    "size": 2,
    "type": "iotda.standard.s2"
  },
  "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
  "instance_type": "standard",
  "order_id": "CS22121614500ABCD",
  "status": "CREATING",
  "tags": [
    {
      "key": "testTagName",
      "value": "testTagValue"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
