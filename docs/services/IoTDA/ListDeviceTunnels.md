# ListDeviceTunnels

用户可通过该接口查询某项目下的所有设备隧道，以实现对设备管理。应用服务器可通过此接口向平台查询设备隧道建立的情况。
- 该API接口在基础版不支持。
- 具体应用可见“设备远程登录”功能，请参见[[设备远程登录](https://support.huaweicloud.com/usermanual-iothub/iot_01_00301.html)](tag:hws)[[设备远程登录](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_00301.html)](tag:hws_hk)。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/tunnels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0121.html)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0121.html)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --device_id
    optional    string    query    **参数说明**：设备ID
```

## 请求示例

```bash
hcloud IoTDA ListDeviceTunnels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tunnels.[N].tunnel_id
    string    隧道ID
  tunnels.[N].device_id
    string    设备ID
  tunnels.[N].create_time
    string    隧道创建时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  tunnels.[N].closed_time
    string    隧道更新时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  tunnels.[N].status
    string    隧道状态 CLOSED | OPEN
  tunnels.[N].source_connect_state.last_update_time
    string    隧道最近一次状态更新时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  tunnels.[N].source_connect_state.status
    string    客户端连接状态 CONNECTED | DISCONNECTED
  tunnels.[N].device_connect_state.last_update_time
    string    隧道最近一次状态更新时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  tunnels.[N].device_connect_state.status
    string    客户端连接状态 CONNECTED | DISCONNECTED
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "closed_time": "20190303T081011Z",
  "create_time": "20190303T081011Z",
  "device_connect_state": {
    "last_update_time": "20190303T081011Z",
    "status": "CONNECTED"
  },
  "device_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
  "source_connect_state": {
    "last_update_time": "20190303T081011Z",
    "status": "CONNECTED"
  },
  "status": "CLOSED",
  "tunnels": [
    {
      "tunnel_id": "d144a524-1997-4b99-94bf-f27128da8a34"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
