# AddDevice

添加设备

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/devices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --node_id
    required    string    body    设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。（注意:NB设备由于模组烧录信息后无法配置，所以NB设备会校验node_id全局唯一。）
  --product_id
    required    string    body    设备关联的产品ID，用于唯一标识一个产品模型，在管理门户导入产品模型后由平台分配获得。
  --auth_info.auth_type
    optional    string    body    鉴权类型。支持密钥认证接入(SECRET)和证书认证接入(CERTIFICATES)两种方式。使用密钥认证接入方式(SECRET)填写secret字段，使用证书认证接入方式(CERTIFICATES)填写fingerprint字段，不填写auth_type默认为密钥认证接入方式(SECRET)
  --auth_info.fingerprint
    optional    string    body    证书指纹，认证类型使用证书认证接入(CERTIFICATES)可填写该字段，注册设备时不填写该字段则取第一次设备接入时的证书指纹。注意：指纹只能为40位十六进制字符串或者64位十六进制字符串；修改设备、查询设备及查询设备列表接口不返回该参数。
  --auth_info.secret
    optional    string    body    设备密钥，认证类型使用密钥认证接入(SECRET)可填写该字段。注意：NB设备密钥由于协议特殊性，只支持十六进制密钥接入；修改设备、查询设备及查询设备列表接口不返回该参数。
  --auth_info.secure_access
    optional    boolean    body    指设备是否通过安全协议方式接入，默认值为true。
    - true：通过安全协议方式接入。
    - false：通过非安全协议方式接入。
  --auth_info.timeout
    optional    integer    body    设备验证码的有效时间，单位：秒，默认值：0
    若设备在有效时间内未接入物联网平台并激活，则平台会删除该设备的注册信息。若设置为“0”，则表示设备验证码不会失效（建议填写为“0”）。注意：只有注册设备接口或者修改设备接口修改timeout时返回该参数。
  --config
    optional    object    body    设备初始配置。用户使用该字段可以为设备指定初始配置，指定后将会根据service_id和desired设置的属性值与产品中对应属性的默认值比对，如果不同，则将以设置的属性值为准写入到设备配置中。
  --description
    optional    string    body    设备的描述信息。
  --device_name
    optional    string    body    设备名称。
  --extension_info
    optional    object    body    设备扩展信息。用户可以自定义任何想要的扩展信息，如果在创建设备时为子设备指定该字段，将会通过MQTT接口“平台通知网关子设备新增“将该信息通知给网关。字段值大小上限为1K。
  --gateway_id
    optional    string    body    父设备ID，用于标识设备所属的父设备。携带该参数时，表示在该父设备下创建一个子设备，这个子设备不与平台直连，此时必须保证这个父设备在平台已存在，创建成功后子设备的gateway_id等于该参数值；不携带该参数时，表示创建一个和平台直连的设备，创建成功后设备的device_id和gateway_id一致。
  --space_id
    optional    string    body    资源空间Id。此参数为非必选参数，用于兼容平台老用户存在多应用的场景。存在多应用的用户需要使用该接口时，必须携带该参数指定注册的设备归属到哪个应用下，否则接口会提示错误。如果用户存在多应用，同时又不想携带该参数，可以联系华为技术支持对用户数据做应用合并。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge AddDevice/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge AddDevice/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_info": {
      "auth_type": "SECRET",
      "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
      "secret": "3b935a250c50dc2c6d481d048cefdc3c",
      "secure_access": true,
      "timeout": 300
    },
    "config": {
      "ip": "127.0.0.1"
    },
    "description": "watermeter device",
    "device_name": "dianadevice",
    "extension_info": {
      "aaa": "xxx",
      "bbb": 0
    },
    "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "node_id": "ABC123456789",
    "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
    "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka"
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge AddDevice/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备ID
  password
    string    设备密钥，认证类型使用密钥认证接入(SECRET)可填写该字段。注意：NB设备密钥由于协议特殊性，只支持十六进制密钥接入；修改设备、查询设备及查询设备列表接口不返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_id": "string",
  "password": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
