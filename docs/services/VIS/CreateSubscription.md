# CreateSubscription

此接口用于用户申请开通视频接入服务

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/subscription`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
```

## 请求示例

```bash
hcloud VIS CreateSubscription --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  user_id
    string    用户ID。
  sip_ip
    string    SIP服务器地址，VIS对外提供的设备注册地址。
  sip_port
    string    SIP服务器端口，VIS对外提供的设备注册端口，固定为5080。
  quota.password.total
    integer    GB/T28181凭证总配额量。
  quota.password.used
    integer    GB/T28181凭证已创建量。
  quota.consecutive_access_time.total
    integer    设备连续接入的总时长。
  quota.consecutive_access_time.used
    integer    设备已使用的时长。
  quota.random_access_time.total
    integer    GB/T28181设备随机接入的总时长。
  quota.random_access_time.used
    integer    GB/T28181设备随机已接入的时长。
  quota.stream.total
    integer    视频流总配额量。
  quota.stream.used
    integer    视频流已创建量。
  quota.active_stream.total
    integer    可激活视频流总配额量。
  quota.active_stream.used
    integer    视频流已激活量。
  quota.device.total
    integer    设备总配额量。
  quota.device.used
    integer    设备已创建量。
  quota.aksk.total
    integer    AKSK凭证总配额量。
  quota.aksk.used
    integer    AKSK凭证已创建量。
  quota.http_num.total
    integer    http_flv总配额数量
  quota.http_num.used
    integer    http_flv已创建数量
  quota.http_active_num.total
    integer    http_flv激活总配额数量
  quota.http_active_num.used
    integer    http_flv已激活数量
  quota.rtmp_num.total
    integer    rtmp总配额数量
  quota.rtmp_num.used
    integer    rtmp已创建数量
  created_at
    string    创建时间，格式为：YYYY-MM-DDTHH:MM:SSZ（UTC时间）。
  is_subscribed
    boolean    用户是否开通服务。
    - true：表示开通。
    - false：表示未开通。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2018-10-25T03:06:10Z",
  "is_subscribed": true,
  "quota": {
    "active_stream": {
      "total": 10,
      "used": 0
    },
    "aksk": {
      "total": 10,
      "used": 0
    },
    "consecutive_access_time": {
      "total": 120,
      "used": 0
    },
    "device": {
      "total": 50,
      "used": 0
    },
    "http_active_num": {
      "total": 5,
      "used": 0
    },
    "http_num": {
      "total": 10,
      "used": 0
    },
    "password": {
      "total": 10,
      "used": 0
    },
    "random_access_time": {
      "total": 240,
      "used": 0
    },
    "rtmp_num": {
      "total": 0,
      "used": 0
    },
    "stream": {
      "total": 50,
      "used": 0
    }
  },
  "sip_ip": "10.95.144.***",
  "sip_port": "5080",
  "user_id": "******6045184a8194e021113e******"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0018",
  "error_msg": "You have already subscribed to VIS."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
