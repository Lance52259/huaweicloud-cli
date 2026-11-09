# ShowEquipmentWlan

查询智能企业网关设备Wlan配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/wlan`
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
```

## 请求示例

```bash
hcloud EC ShowEquipmentWlan --cli-profile=profileName --domain_id=value --equipment_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
