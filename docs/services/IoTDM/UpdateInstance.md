# UpdateInstance

修改设备接入实例信息。


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  --access_info.access_type
    optional    string    body    **参数说明**：接入地址的类型，如应用接入的HTTPS协议的取值为：APP_HTTPS，设备接入的MQTT协议的取值为：DEVICE_MQTT。
    **取值范围**：
    - APP_HTTPS：应用接入HTTPS协议
    - APP_AMQP：应用接入AMQP协议
    - APP_MQTT：应用接入MQTT协议
    - DEVICE_COAP：设备接入COAP协议
    - DEVICE_MQTT：设备接入MQTT协议
    - DEVICE_HTTPS：设备接入HTTPS协议
  --access_info.domain_name
    optional    string    body    **参数说明**：接入域名，如果需要更新域名，则携带该字段。
  --access_info.ip_whitelist.allow_list.[N].address
    optional    string    body    **参数说明**：白名单ip地址。
  --access_info.ip_whitelist.allow_list.[N].description
    optional    string    body    **参数说明**：描述。
  --access_info.ip_whitelist.enable
    optional    boolean    body    **参数说明**：启用Ip白名单访问控制。
  --access_info.public_addresses_enable
    optional    boolean    body    **参数说明**：是否配置公网接入地址。约束：access_type为APP_HTTPS/APP_AMQP/APP_MQTT的公网地址会同时被解绑或绑定。access_type为DEVICE_MQTT/DEVICE_HTTPS的公网地址会同时被解绑或绑定。
    **取值范围**：
    - true：配置公网接入地址，平台将自动分配公网接入地址。
    - false: 解绑公网接入地址，解绑公网地址不会被删除，再次配置公网地址将绑定原来的公网地址。
  --description
    optional    string    body    **参数说明**：设备接入实例的描述信息。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_，,.。、&-等字符的组合
  --forwarding_info.enable_snat
    optional    boolean    body    **参数说明**：是否启用SNAT配置。企业版实例开启SNAT配置后，可以在公共网络中进行外部通信。
    约束：只有企业版实例支持配置SNAT配置，SNAT配置开启后将不支持关闭。
    **取值范围**：
    - true: 启用SNAT配置
  --name
    optional    string    body    **参数说明**：实例名称。
    **取值范围**：由中文字符，英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
  --operate_window.end_time
    optional    string    body    **参数说明**：变更时间窗结束时间，UTC时间，格式为："HH:mm"
  --operate_window.start_time
    optional    string    body    **参数说明**：变更时间窗开始时间，UTC时间，格式为："HH:mm"
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDM UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDM UpdateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_info": {
      "access_type": "string",
      "domain_name": "domain",
      "ip_whitelist": {
        "allow_list": [
          {
            "address": "127.0.0.1",
            "description": "description"
          }
        ],
        "enable": "false"
      },
      "public_addresses_enable": true
    },
    "description": "IoTDA instance for test.",
    "forwarding_info": {
      "enable_snat": "false"
    },
    "name": "iotda_instance",
    "operate_window": {
      "end_time": "22:00",
      "start_time": "18:00"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDM UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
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
  charge_mode
    string    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  name
    string    **参数说明**：实例名称。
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
  region_id
    string    **参数说明**：实例所属region。
  description
    string    **参数说明**：设备接入实例的描述信息。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_，,.。、&-等字符的组合。
  access_infos.[N].type
    string    **参数说明**：接入地址的类型，如应用接入的HTTPS协议的取值为：APP_HTTPS，设备接入的MQTT协议的取值为：DEVICE_MQTT。
    **取值范围**：
    - APP_HTTPS：应用接入HTTPS协议
    - APP_AMQP：应用接入AMQP协议
    - APP_MQTT：应用接入MQTT协议
    - DEVICE_COAP：设备接入COAP协议
    - DEVICE_MQTT：设备接入MQTT协议
    - DEVICE_HTTPS：设备接入HTTPS协议
  access_infos.[N].port
    integer    **参数说明**：实例的应用/设备的安全接入端口。
  access_infos.[N].non_tls_port
    integer    **参数说明**：实例的应用/设备的非安全接入端口。返回null时表示该类型的接入地址不支持非安全端口接入。
  access_infos.[N].websocket_port
    integer    **参数说明**：基于WebSocket的MQTT接入端口。返回null时表示该类型的接入地址不支持WebSocket端口接入。
  access_infos.[N].domain_name
    string    **参数说明**：实例的接入域名。
  access_infos.[N].private_addresses.[N]
    array<string>    **参数说明**：实例的私网接入地址列表。
  access_infos.[N].public_address.[N]
    array<string>    **参数说明**：实例的公网接入地址。
  access_infos.[N].ipv6_address.[N]
    array<string>    **参数说明**：实例的ipv6接入地址列表。
  access_infos.[N].ip_whitelist.enable
    boolean    **参数说明**：启用Ip白名单访问控制。
  access_infos.[N].ip_whitelist.allow_list.[N].address
    string    **参数说明**：白名单ip地址。
  access_infos.[N].ip_whitelist.allow_list.[N].description
    string    **参数说明**：描述。
  create_time
    string    **参数说明**：实例的创建时间。时间格式例如：2023-01-28T06:57:52Z。
  update_time
    string    **参数说明**：实例的最近一次更新的时间。时间格式例如：2023-01-28T06:57:52Z。
  enterprise_project_id
    string    **参数说明**：企业项目Id。
  tags.[N].key
    string    **参数说明**：标签键，标签的键可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@，首尾不能有空格字符。
  tags.[N].value
    string    **参数说明**：标签值，可为空字符串和null，标签的值可用字母(包含中文)、数字、空格和以下字符：下划线(_)点(.)冒号(:)等号(=)加号(+)中划线(-)以及@。
  order_id
    string    **参数说明**：订单号，仅包年包月实例返回该参数。[查看订单详情请参考[查询订单详情](https://support.huaweicloud.com/api-bpconsole/zh-cn_topic_0075746564.html)。](tag:hws)
  operate_window.start_time
    string    **参数说明**：变更时间窗开始时间，UTC时间，格式为："HH:mm"
  operate_window.end_time
    string    **参数说明**：变更时间窗结束时间，UTC时间，格式为："HH:mm"
  additional_params.vpc_id
    string    **参数说明**：企业版实例的VPCID。
  additional_params.subnet_id
    string    **参数说明**：企业版实例的子网ID。
  additional_params.security_group_id
    string    **参数说明**：企业版实例的安全组ID。
  additional_params.ciphering_algorithm
    string    **参数说明**：实例支持的加密算法。
    **取值范围**：
    - COMMON_ALGORITHM: 通用加密算法（支持RSA，SHA256等国际通用的密码算法）
    - SM_ALGORITHM: 支持SM系列商密算法（支持SM2，SM3，SM4等国密算法）
  additional_params.forwarding_info.eip
    string    **参数说明**：NAT网关绑定的EIP。
  additional_params.forwarding_info.enable_snat
    boolean    **参数说明**：是否启用SNAT配置。
    **取值范围**：
    - true: SNAT配置已启用
    - false: SNAT配置未启用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_infos": [
    {
      "domain_name": "example.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": null,
      "port": 5671,
      "public_address": [],
      "type": "APP_AMQP",
      "websocket_port": null
    },
    {
      "domain_name": "example1.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": null,
      "port": 443,
      "public_address": [],
      "type": "APP_HTTPS",
      "websocket_port": null
    },
    {
      "domain_name": "example2.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": 1883,
      "port": 8883,
      "public_address": [],
      "type": "DEVICE_MQTT",
      "websocket_port": 443
    },
    {
      "domain_name": "example3.myhuaweicloud.com",
      "ip_whitelist": null,
      "ipv6_address": [],
      "non_tls_port": 5683,
      "port": 5684,
      "public_address": [],
      "type": "DEVICE_COAP",
      "websocket_port": null
    }
  ],
  "additional_params": null,
  "charge_mode": "prePaid",
  "create_time": "2023-01-28T06:57:52Z",
  "description": "IoTDA instance for production.",
  "enterprise_project_id": "d22e47e9-cfad-4254-8a29-d2a56a07681d",
  "flavor": {
    "size": 1,
    "type": "iotda.standard.s1"
  },
  "instance_id": "8561675c-d8a3-4956-9884-9cf9cbdd3134",
  "instance_type": "standard",
  "name": "iotda_instance",
  "operate_window": {
    "end_time": "24:00",
    "start_time": "22:00"
  },
  "order_id": "CS22121614500ABCD",
  "region_id": "cn-north-4",
  "status": "ACTIVE",
  "tags": [
    {
      "key": "testTagName",
      "value": "testTagValue"
    }
  ],
  "update_time": "2023-01-28T06:58:52Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
