# CreateDeviceProxy

应用服务器可调用此接口在物联网平台创建一个动态设备代理规则，用于子设备自主选择网关设备上线和上报消息，即代理组下的任意网关下的子设备均可以通过代理组里其他设备上线([[网关更新子设备状态](https://support.huaweicloud.com/api-iothub/iot_06_v5_3022.html)](tag:hws) [[网关更新子设备状态](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_3022.html)](tag:hws_hk))然后进行数据上报([[网关批量设备属性上报](https://support.huaweicloud.com/api-iothub/iot_06_v5_3006.html)](tag:hws) [[网关更新子设备状态](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_3006.html)](tag:hws_hk))。
- 单实例最多可以配置10个设备代理
- 单账号调用该接口的 TPS 限制最大为1/S(每秒1次请求数)

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-proxies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0121.html)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0121.html)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --Stage-Auth-Token
    optional    string    header    Stage用户的Token, 仅提供给IoStage服务使用
  --app_id
    required    string    body    **参数说明**：资源空间ID。携带该参数指定创建的设备归属到哪个资源空间下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --proxy_devices.[N]
    required    array<string>    body    **参数说明**：代理设备列表，列表内所有设备共享网关权限，即列表内任意一个网关下的子设备可以通过组里任意一个网关上线然后进行数据上报。
    **取值范围**：列表内填写设备id，列表内最少有2个设备id，最多有10个设备id，设备id取值范围：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合，建议不少于4个字符。
  --proxy_name
    required    string    body    **参数说明**：设备代理名称
  --effective_time_range.end_time
    optional    string    body    设备代理失效的时间，必须大于start_time，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'
  --effective_time_range.start_time
    optional    string    body    设备代理开始生效的时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateDeviceProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateDeviceProxy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "effective_time_range": {
      "end_time": "20200812T121212Z",
      "start_time": "20200812T121212Z"
    },
    "proxy_devices": [
      {}
    ],
    "proxy_name": "jeQDJQZltU8iKgFFoW060F5SGZka"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateDeviceProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  proxy_id
    string    **参数说明**：代理ID。用来唯一标识一个代理规则
  proxy_name
    string    **参数说明**：设备代理名称
  proxy_devices.[N]
    array<string>    **参数说明**：代理设备组，组内所有设备共享网关权限，即组内任意一个网关下的子设备可以通过组里任意一个网关上线然后进行数据上报。
  effective_time_range.start_time
    string    设备代理开始生效的时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'
  effective_time_range.end_time
    string    设备代理失效的时间，必须大于start_time，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'
  app_id
    string    **参数说明**：资源空间ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "effective_time_range": {
    "end_time": "20210812T121212Z",
    "start_time": "20200812T121212Z"
  },
  "proxy_devices": [
    "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "d4922d8a-6c8e-4396-852c-164aefa6638g"
  ],
  "proxy_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "proxy_name": "testAPP01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
