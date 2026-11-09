# ShowEquipmentOspf

查询智能企业网关设备OSPF配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/ospf`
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
hcloud EC ShowEquipmentOspf --cli-profile=profileName --domain_id=value --equipment_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ospf_enabled
    boolean    是否启用OSPF
  area_id
    integer    区域标识
  post_to_cloud
    boolean    发布到企业连接网络
  hello_timer
    integer    发送Hello报文的时间间隔，单位是秒
  router_id
    string    点分十进制格式，OSPF协议使用全网唯一的Router ID
  interfaces.[N]
    array<string>    启用OSPF协议的接口列表
  filter_enabled
    boolean    是否启用前缀过滤
  trust_list.[N]
    array<string>    白名单列表
  block_list.[N]
    array<string>    黑名单列表
  cloud_subnet_list.[N]
    array<string>    上云子网列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_id": 10,
  "block_list": null,
  "cloud_subent_list": null,
  "filter_enabled": false,
  "hello_timer": 100,
  "interfaces": [
    "GigabitEthernet0/0/1",
    "GigabitEthernet0/0/8"
  ],
  "ospf_enabled": true,
  "post_to_cloud": true,
  "router_id": "192.168.10.1",
  "trust_list": null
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
