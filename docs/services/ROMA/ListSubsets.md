# ListSubsets

查询子设备

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/subsets`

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
  --device_name
    optional    string    query    设备名称
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --online_status
    optional    integer    query    设备状态 0-未连接 1-在线 2-离线
  --status
    optional    integer    query    设备状态 0-启动 1-停用
```

## 请求示例

1. 执行 `hcloud ROMA ListSubsets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListSubsets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_name": "value",
    "limit": 1,
    "offset": 1,
    "online_status": 1,
    "status": 1
  }
}
```

```bash
hcloud ROMA ListSubsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].id
    integer    设备ID
  items.[N].device_id
    integer    设备ID（兼容20.0）
  items.[N].parent_device_id
    integer    父设备ID
  items.[N].parent_device_name
    string    父设备名称
  items.[N].product.product_id
    integer    产品ID，未填写厂商ID+型号时产品ID必填
  items.[N].product.product_name
    string    产品名称
  items.[N].product.manufacturer_id
    string    厂商ID，未填写产品ID时厂商ID和型号必填
  items.[N].product.model
    string    型号，未填写产品ID时厂商ID和型号必填
  items.[N].product.protocol_type
    integer    产品的协议类型：0-mqtt，1-coap，2-modbus，3-http, 4-opcua
  items.[N].product.product_type
    integer    产品类型：0-普通产品 1-网关产品
  items.[N].device_name
    string    设备名称，支持中文、中文标点符号（）。；，：“”、？《》及英文大小写、数字及英文符号()_,#.?'-@%&!, 长度2-64
  items.[N].instance_id
    string    实例id
  items.[N].client_id
    string    设备客户端ID，平台生成的设备唯一标识
  items.[N].node_id
    string    设备物理编号，通常使用MAC或者IMEI号，支持英文大小写，数字，下划线和中划线，长度2-64
  items.[N].status
    integer    设备状态 0-启用 1-禁用
  items.[N].online_status
    integer    是否在线 0-未连接 1-在线 2-离线
  items.[N].description
    string    备注
  items.[N].authentication.user_name
    string    一型一密/一机一密的用户名
  items.[N].authentication.password
    string    一型一密/一机一密的密码，输入要求：至少1个数字，1个大写字母，1个小写字母，1个特殊字符(~!@#$%^&*()-_=+|[{}];:<>/?)，长度8-32个字符
  items.[N].created_user.user_id
    string    用户ID
  items.[N].created_user.user_name
    string    用户名
  items.[N].last_updated_user.user_id
    string    用户ID
  items.[N].last_updated_user.user_name
    string    用户名
  items.[N].tags.[N]
    array<string>    标签
  items.[N].created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  items.[N].last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
  items.[N].connect_address
    string    设备接入地址
  items.[N].ssl_connect_address
    string    设备接入SSL地址
  items.[N].ipv6_connect_address
    string    设备接入IPV6地址
  items.[N].ipv6_ssl_connect_address
    string    设备接入IPV6 SSL地址
  items.[N].app_id
    string    应用ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
