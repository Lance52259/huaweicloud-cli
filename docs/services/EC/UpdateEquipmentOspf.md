# UpdateEquipmentOspf

配置智能企业网关设备OSPF协议

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/ospf`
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
  --ospf_enabled
    required    boolean    body    是否启用OSPF
  --area_id
    optional    integer    body    区域标识
  --block_list.[N]
    optional    array<string>    body    黑名单列表
  --cloud_subnet_list.[N]
    optional    array<string>    body    上云子网列表
  --filter_enabled
    optional    boolean    body    是否启用前缀过滤
  --hello_timer
    optional    integer    body    发送Hello报文的时间间隔，单位是秒
  --interfaces.[N]
    optional    array<string>    body    启用OSPF协议的接口列表
  --post_to_cloud
    optional    boolean    body    发布到企业连接网络
  --router_id
    optional    string    body    点分十进制格式，OSPF协议使用全网唯一的Router ID
  --trust_list.[N]
    optional    array<string>    body    白名单列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC UpdateEquipmentOspf --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEquipmentOspf --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "area_id": 0,
    "block_list": [
      {}
    ],
    "cloud_subnet_list": [
      {}
    ],
    "filter_enabled": true,
    "hello_timer": 0,
    "interfaces": [
      {}
    ],
    "ospf_enabled": true,
    "post_to_cloud": true,
    "router_id": "string",
    "trust_list": [
      {}
    ]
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
hcloud EC UpdateEquipmentOspf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "area_id": 1,
  "block_list": [],
  "cloud_subnet_list": [],
  "filter_enabled": true,
  "hello_timer": 10,
  "interfaces": [
    "GigabitEthernet0/0/1",
    "GigabitEthernet0/0/2"
  ],
  "ospf_enabled": true,
  "post_to_cloud": true,
  "router_id": "192.168.10.1",
  "trust_list": [
    "192.168.1.0/24",
    "192.168.2.0/24",
    "192.168.3.0/24"
  ]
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
