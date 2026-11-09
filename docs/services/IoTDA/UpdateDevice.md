# UpdateDevice

应用服务器可调用此接口修改物联网平台中指定设备的基本信息。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/devices/{{device_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --device_id
    required    string    path    **参数说明**：设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --auth_info.secure_access
    optional    boolean    body    **参数说明**：指设备是否通过安全协议方式接入。
    **取值范围**：
    - true：通过安全协议方式接入。
    - false：通过非安全协议方式接入。非安全接入的设备存在被仿冒等安全风险，请谨慎使用。
  --auth_info.timeout
    optional    integer    body    **参数说明**：设备接入的有效时间，单位：秒，默认值：0。若设备在有效时间内未接入物联网平台并激活，则平台会删除该设备的注册信息。若设置为“0”，则表示平台不会删除该设备的注册信息（建议填写为“0”）。
  --description
    optional    string    body    **参数说明**：设备的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --device_name
    optional    string    body    **参数说明**：设备名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合，建议不少于4个字符。
  --extension_info
    optional    object    body    **参数说明**：设备扩展信息。用户可以自定义任何想要的扩展信息，修改子设备信息时不会下发给网关。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDevice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_info": {
      "secure_access": true,
      "timeout": 0
    },
    "description": "watermeter device",
    "device_name": "dianadevice",
    "extension_info": {
      "aaa": "xxx",
      "bbb": 0
    }
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    资源空间ID。
  app_name
    string    资源空间名称。
  device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  node_id
    string    设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。
  gateway_id
    string    网关ID，用于标识设备所属的父设备，即父设备的设备ID。当设备是直连设备时，gateway_id与设备的device_id一致。当设备是非直连设备时，gateway_id为设备所关联的父设备的device_id。
  device_name
    string    设备名称。
  node_type
    string    设备节点类型。
    - ENDPOINT：非直连设备。
    - GATEWAY：直连设备或网关。
    - UNKNOWN：未知。
  description
    string    设备的描述信息。
  fw_version
    string    设备的固件版本。
  sw_version
    string    设备的软件版本。
  device_sdk_version
    string    设备的sdk信息。
  auth_info.auth_type
    string    **参数说明**：鉴权类型。注意：不填写auth_type默认为密钥认证接入方式(SECRET)。
    **取值范围**：
    - SECRET:使用密钥认证接入方式。
    - CERTIFICATES:使用证书认证接入方式。
  auth_info.secret
    string    **参数说明**：设备密钥，认证类型使用密钥认证接入(SECRET)可填写该字段。注意：NB设备密钥由于协议特殊性，只支持十六进制密钥接入；查询设备列表接口不返回该参数。
    **取值范围**：长度不低于8不超过32，只允许字母、数字、下划线（_）、连接符（-）的组合。
  auth_info.secondary_secret
    string    **参数说明**：设备备用密钥，认证类型使用密钥认证接入(SECRET)该字段有效，当主密钥校验不通过时，会启用辅密钥校验，辅密钥与主密钥有相同的效力；辅密钥对coap协议接入的设备不生效。注意：NB设备密钥由于协议特殊性，只支持十六进制密钥接入；查询设备列表接口不返回该参数。
    **取值范围**：长度不低于8不超过32，只允许字母、数字、下划线（_）、连接符（-）的组合。
  auth_info.fingerprint
    string    **参数说明**：证书指纹，认证类型使用证书认证接入(CERTIFICATES)该字段有效，注册设备时不填写该字段则取第一次设备接入时的证书指纹。
    **取值范围**：长度为40的十六进制字符串或者长度为64的十六进制字符串。
  auth_info.secondary_fingerprint
    string    **参数说明**：证书备用指纹，认证类型使用证书认证接入(CERTIFICATES)该字段有效，当主指纹校验不通过时，会启用辅指纹校验，辅指纹与主指纹有相同的效力。
    **取值范围**：长度为40的十六进制字符串或者长度为64的十六进制字符串。
  auth_info.secure_access
    boolean    **参数说明**：指设备是否通过安全协议方式接入。
    **取值范围**：
    - true：通过安全协议方式接入。
    - false：通过非安全协议方式接入。非安全接入的设备存在被仿冒等安全风险，请谨慎使用。
  auth_info.timeout
    integer    **参数说明**：设备接入的有效时间，单位：秒，默认值：0
    若设备在有效时间内未接入物联网平台并激活，则平台会删除该设备的注册信息。若设置为“0”，则表示平台不会删除该设备的注册信息（建议填写为“0”）。
    注意：该参数只对直连设备生效。
  product_id
    string    设备关联的产品ID，用于唯一标识一个产品模型。
  product_name
    string    设备关联的产品名称。
  status
    string    设备的状态。
    - ONLINE：设备在线。
    - OFFLINE：设备离线。
    - ABNORMAL：设备异常。
    - INACTIVE：设备未激活。
    - FROZEN：设备冻结。
  create_time
    string    在物联网平台注册设备的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  connection_status_update_time
    string    设备最近一次连接状态(ONLINE:在线，OFFLINE：离线，ABNORMAL：异常)变化时间。格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z' ，如2015-12-12T12:12:122Z。
  active_time
    string    设备激活时间。格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z' ，如2015-12-12T12:12:122Z。
  tags.[N].tag_key
    string    **参数说明**：标签键，在同一资源下标签键唯一。绑定资源时，如果设置的键已存在，则将覆盖之前的标签值。如果设置的键值不存在，则新增标签。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合。
  tags.[N].tag_value
    string    **参数说明**：标签值。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
  modules.[N].module_name
    string    模块名称。
  modules.[N].module_version
    string    模块版本号。
  extension_info
    object    设备扩展信息。用户可以自定义任何想要的扩展信息，如果在创建设备时为子设备指定该字段，将会通过MQTT接口“平台通知网关子设备新增“将该信息通知给网关。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_time": "2019-03-03T08:10:111Z",
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "app_name": "testAPP01",
  "auth_info": {
    "auth_type": "SECRET",
    "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "secure_access": true,
    "timeout": 0
  },
  "connection_status_update_time": "2019-03-03T08:10:111Z",
  "create_time": "20190303T081011Z",
  "description": "watermeter device",
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "device_name": "dianadevice",
  "extension_info": {
    "aaa": "xxx",
    "bbb": 0
  },
  "fw_version": "1.1.0",
  "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "node_id": "ABC123456789",
  "node_type": "ENDPOINT",
  "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
  "product_name": "Thermometer",
  "status": "ONLINE",
  "sw_version": "1.1.0",
  "tags": [
    {
      "tag_key": "testTagName",
      "tag_value": "testTagValue"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
