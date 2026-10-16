# ExecuteInstanceAuthToken

租户实例串流前获取设备的device_token，
调用此api的前提条件是租户需要先购买koophone云手机实例。
调用该接口获取云机实例的device_token后作为鉴权信息，并携带云机实例的device_id去调用返参中的信令地址（signaling_url）。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/auth`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
```

## 请求示例

```bash
hcloud KooPhone ExecuteInstanceAuthToken --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.resource.sdk.internal.address
    string    内网ip地址
  data.resource.sdk.internal.aport
    string    音频端口
  data.resource.sdk.internal.atype
    string    音频类型
  data.resource.sdk.internal.address_ipv6
    string    ipv6地址
  data.resource.sdk.external.address
    string    外网eip地址
  data.resource.sdk.external.aport
    integer    音频端口
  data.resource.sdk.external.atype
    integer    音频类型
  data.resource.sdk.external.address_ipv6
    string    外网ipv6地址
  data.resource.sdk.external.address_adn
    string    adn地址
  data.resource.rtc.ice_signaling.signaling_url
    string    信令服务访问地址
  data.resource.rtc.ice_signaling.expired_time
    string    streaming时长。单位秒
  data.resource.rtc.ice_signaling.ice_servers.[N]
    array<string>    ICE 服务器
  data.resource.device_id
    string    设备id
  data.resource.kp_id
    string    云机实例Id，如whklpuo1
  data.resource.fingerprint_id
        真机指纹
  data.resource.ip_proxy
        ip代理
  data.resource.app_ip_synchronize_list
    string    指定应用
  data.device_token
    string    设备鉴权token
  data.streamingId
    string    串流id标识
  error_code
    string    错误码
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "device_token": "dee5081f40c83ddea3ded91c387351e9",
    "resource": {
      "app_ip_synchronize_list": "7b0cd026df8d495b8a65",
      "device_id": "7b0cd026df8d495b8a65d628d7bec433",
      "fingerprint_id": 0,
      "ip_proxy": 0,
      "kp_id": "Q39YyZvI",
      "rtc": {
        "ice_signaling": {
          "expired_time": null,
          "ice_servers": [],
          "signaling_url": "http://100.93.2.248:18082"
        }
      },
      "sdk": {
        "external": {
          "address": "10.83.71.187",
          "address_adn": null,
          "address_ipv6": null,
          "aport": 10030,
          "atype": 1
        },
        "internal": {
          "address": null,
          "address_adn": null,
          "address_ipv6": null,
          "aport": null,
          "atype": null
        }
      }
    },
    "streamingId": "81f40c83ddea3ded91c387351e9"
  },
  "error_code": "0",
  "error_msg": "ok"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
