# UpdateEquipmentWlan

配置智能企业网关设备Wlan

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/wlan`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
  --support_wlan
    required    boolean    body    是否支持wlan，提供给UI识别是否显示Wi-Fi配置页面
  --wlan_enabled
    required    boolean    body    是否使能wlan，取值为true时，必须填写name、security_enabled、name_hided
  --authentication_method
    optional    string    body    认证类型
  --encrption_method
    optional    string    body    加密方式，认证类型为WPA或者WPA2时，可选TKIP、AES
  --name
    optional    string    body    Wi-Fi名称，长度1-32个字符，不支持中文字符，特殊字符只支持!~@_.?
  --name_hided
    optional    boolean    body    是否隐藏Wi-Fi名称
  --password
    optional    string    body    Wi-Fi密码，长度8-63个字符，包含大写字母、小写字母、数字、特殊字符中至少两种，不能和Wi-Fi名称及名称逆序相同，特殊字符只支持!~@_.?
  --security_enabled
    optional    boolean    body    是否开启无线安全，取值为true时，必须填写authentication_method、encrption_method
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC UpdateEquipmentWlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEquipmentWlan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authentication_method": "WPA",
    "encrption_method": "TKIP",
    "name": "string",
    "name_hided": true,
    "password": "string",
    "security_enabled": true,
    "support_wlan": true,
    "wlan_enabled": true
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC UpdateEquipmentWlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  support_wlan
    boolean    是否支持wlan，提供给UI识别是否显示Wi-Fi配置页面
  wlan_enabled
    boolean    是否使能wlan，取值为true时，必须填写name、security_enabled、name_hided
  name
    string    Wi-Fi名称，长度1-32个字符，不支持中文字符，特殊字符只支持!~@_.?
  security_enabled
    boolean    是否开启无线安全，取值为true时，必须填写authentication_method、encrption_method
  password
    string    Wi-Fi密码，长度8-63个字符，包含大写字母、小写字母、数字、特殊字符中至少两种，不能和Wi-Fi名称及名称逆序相同，特殊字符只支持!~@_.?
  authentication_method
    string    认证类型
  encrption_method
    string    加密方式，认证类型为WPA或者WPA2时，可选TKIP、AES
  name_hided
    boolean    是否隐藏Wi-Fi名称
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "authentication_method": "WPA2",
  "encrption_method": "AES",
  "name": "test",
  "name_hided": false,
  "password": "******",
  "security_enabled": true,
  "support_wlan": true,
  "wlan_enabled": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
