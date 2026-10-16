# ShowFlowBlock

查询流量封禁信息

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/ddos/flow-block`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    query    instanceId
```

## 请求示例

```bash
hcloud AAD ShowFlowBlock/v2 --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  ips.[N].ip_id
    string    ip id
  ips.[N].ip
    string    ip
  ips.[N].isp
    string    线路
  ips.[N].data_center
    string    数据中心
  ips.[N].foreign_switch_status
    integer    海外区域封禁状态 0-关闭 1-开启
  ips.[N].udp_switch_status
    integer    UDP协议禁用 0-关闭 1-开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "data_center": "string",
      "foreign_switch_status": 7,
      "ip": "string",
      "ip_id": "string",
      "isp": "string",
      "udp_switch_status": 26
    }
  ],
  "total": 24
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
