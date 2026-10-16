# UpdateEquipmentWlan

配置智能企业网关设备Wlan

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/wlan`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud EC UpdateEquipmentWlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEquipmentWlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "authentication_method": "value",
    "encrption_method": "value",
    "name": "value",
    "name_hided": true,
    "password": "value",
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

```bash
hcloud EC UpdateEquipmentWlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
