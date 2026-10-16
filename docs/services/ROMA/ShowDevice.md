# ShowDevice

查询设备详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    required    integer    path    设备ID
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud ROMA ShowDevice --cli-profile=profileName --project_id=value --device_id=1 --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    权限
  id
    integer    设备ID
  device_id
    integer    设备ID（兼容20.0）
  parent_device_id
    integer    父设备ID
  parent_device_name
    string    父设备名称
  product.product_id
    integer    产品ID，未填写厂商ID+型号时产品ID必填
  product.product_name
    string    产品名称
  product.manufacturer_id
    string    厂商ID，未填写产品ID时厂商ID和型号必填
  product.model
    string    型号，未填写产品ID时厂商ID和型号必填
  product.protocol_type
    integer    产品的协议类型：0-mqtt，1-coap，2-modbus，3-http, 4-opcua
  product.product_type
    integer    产品类型：0-普通产品 1-网关产品
  device_name
    string    设备名称，支持中文、中文标点符号（）。；，：“”、？《》及英文大小写、数字及英文符号()_,#.?'-@%&!, 长度2-64
  instance_id
    string    实例id
  client_id
    string    设备客户端ID，平台生成的设备唯一标识
  node_id
    string    设备物理编号，通常使用MAC或者IMEI号，支持英文大小写，数字，下划线和中划线，长度2-64
  app_name
    string    应用名称
  status
    integer    设备状态 0-启用 1-禁用
  online_status
    integer    是否在线 0-未连接 1-在线 2-离线
  description
    string    备注
  authentication.user_name
    string    一型一密/一机一密的用户名
  authentication.password
    string    一型一密/一机一密的密码，输入要求：至少1个数字，1个大写字母，1个小写字母，1个特殊字符(~!@#$%^&*()-_=+|[{}];:<>/?)，长度8-32个字符
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  tags.[N]
    array<string>    标签
  created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
  connect_address
    string    设备接入地址
  ssl_connect_address
    string    设备接入SSL地址
  ipv6_connect_address
    string    设备接入IPV6地址
  ipv6_ssl_connect_address
    string    设备接入IPV6 SSL地址
  last_login_datetime
    integer    最后登录时间
  node_type
    integer    节点类型 0-直连 1-网关 2-子设备
  device_type
    integer    设备类型<br>0-普通设备（无子设备也无父设备）<br>1-网关设备(可挂载子设备)<br>2-子设备(归属于某个网关设备)
  client_ip
    string    客户端ip
  keep_alive
    string    心跳时间
  last_active_time
    integer    最后登录时间
  version
    string    设备版本
  app_id
    string    应用ID
  plugin_id
    integer    modbus和opcua设备特有，表示插件Id 1-modbus插件 2-opcua插件
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
