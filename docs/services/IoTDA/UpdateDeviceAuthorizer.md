# UpdateDeviceAuthorizer

应用服务器可调用此接口在物联网平台更新指定id的自定义鉴权。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/device-authorizers/{{authorizer_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --authorizer_id
    required    string    path    自定义鉴权ID
  --authorizer_name
    optional    string    body    **参数说明**：自定义鉴权器名称，同一租户下的自定义鉴权器名称不能重复。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --cache_enable
    optional    boolean    body    **参数说明**：是否开启缓存，默认为false，设备为true时，当设备入参（username，clientId，password，以及证书信息，函数urn）不变时，当缓存结果存在时，将直接使用缓存结果，建议在调试时设置为false，生产时设置为true，避免频繁调用函数。
  --default_authorizer
    optional    boolean    body    **参数说明**：当前自定义鉴权是否为默认的鉴权方式，默认为false，当设置为true时，用户所有支持SNI的设备，如果在鉴权时不指定使用特定的设备鉴权，将统一使用当前鉴权器策略进行鉴权。
  --func_urn
    optional    string    body    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，即自定义鉴权器对应的处理函数地址。
  --signing_enable
    optional    boolean    body    **参数说明**：是否启动签名校验，启动签名校验后不满足签名要求的鉴权信息将被拒绝，以减少无效的函数调用。推荐用户进行安全的签名校验，默认开启，开启时signing_token与signing_public_key必填。
  --signing_public_key
    optional    string    body    **参数说明**：签名校验的公钥，开启签名校验时使用。用于认证设备携带的签名信息是否正确。
  --signing_token
    optional    string    body    **参数说明**：签名校验的Key值，开启签名校验时使用。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --status
    optional    string    body    **参数说明**：是否激活该鉴权方式，默认为激活。
    - ACTIVE：该鉴权为激活状态。
    - INACTIVE：该鉴权为停用状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateDeviceAuthorizer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDeviceAuthorizer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorizer_name": "myTest",
    "cache_enable": false,
    "default_authorizer": false,
    "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
    "signing_enable": true,
    "signing_public_key": "string",
    "signing_token": "string",
    "status": "ACTIVE"
  },
  "path": {
    "authorizer_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateDeviceAuthorizer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authorizer_id
    string    **参数说明**：自定义鉴权ID。
  authorizer_name
    string    **参数说明**：自定义鉴权器名称，同一租户下的自定义鉴权器名称不能重复。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  func_name
    string    **参数说明**：函数名称。
  func_urn
    string    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数，即自定义鉴权器对应的处理函数地址。
  signing_enable
    boolean    **参数说明**：是否启动签名校验，启动签名校验后不满足签名要求的鉴权信息将被拒绝，以减少无效的函数调用。推荐用户进行安全的签名校验，默认开启。
  signing_token
    string    **参数说明**：签名校验的Key值，开启签名校验时使用。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  signing_public_key
    string    **参数说明**：签名校验的公钥，开启签名校验时使用。用于认证设备携带的签名信息是否正确。
  default_authorizer
    boolean    **参数说明**：是否为默认的鉴权方式，默认为false。
  status
    string    **参数说明**：是否激活该鉴权方式
    - ACTIVE：该鉴权为激活状态。
    - INACTIVE：该鉴权为停用状态。
  cache_enable
    boolean    **参数说明**：是否开启缓存，默认为false，设备为true时，当设备入参（username，clientId，password，以及证书信息，函数urn）不变时，当缓存结果存在时，将直接使用缓存结果，建议在调试时设置为false，生产时设置为true，避免频繁调用函数。
  create_time
    string    在物联网平台进行自定义鉴权相关操作的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  update_time
    string    在物联网平台更新自定义鉴权相关操作的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizer_id": "5c90fa7d3c4e4405e8525079",
  "authorizer_name": "myTest",
  "cache_enable": false,
  "create_time": "20231031T070547Z",
  "default_authorizer": false,
  "func_name": "mqtt_auth",
  "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
  "signing_enable": true,
  "signing_public_key": "string",
  "signing_token": "string",
  "status": "ACTIVE",
  "update_time": "20231031T070947Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
