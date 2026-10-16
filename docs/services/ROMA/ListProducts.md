# ListProducts

查询产品

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    optional    string    query    应用ID
  --app_name
    optional    string    query    应用名称
  --created_date_end
    optional    integer    query    创建时间截止，格式timestamp(ms)，使用UTC时区
  --created_date_start
    optional    integer    query    创建时间起始，格式timestamp(ms)，使用UTC时区
  --created_user_name
    optional    string    query    创建用户
  --device_type
    optional    string    query    产品的设备类型，默认Default
  --id
    optional    string    query    产品ID
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --manufacturer_id
    optional    string    query    厂商ID
  --manufacturer_name
    optional    string    query    厂商名称
  --model
    optional    string    query    型号
  --name
    optional    string    query    产品名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --product_serial
    optional    string    query    产品唯一序列（系统唯一值，用于MQS的TOPIC中标记产品）
  --product_type
    optional    integer    query    产品类型，0-普通产品(不支持子设备) 1-网关产品
  --protocol_type
    optional    integer    query    产品的协议类型 0-mqtt 2-modbus 4-opcua
```

## 请求示例

1. 执行 `hcloud ROMA ListProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_name": "value",
    "created_date_end": 1,
    "created_date_start": 1,
    "created_user_name": "value",
    "device_type": "value",
    "id": "value",
    "limit": 1,
    "manufacturer_id": "value",
    "manufacturer_name": "value",
    "model": "value",
    "name": "value",
    "offset": 1,
    "product_serial": "value",
    "product_type": 1,
    "protocol_type": 1
  }
}
```

```bash
hcloud ROMA ListProducts --cli-profile=profileName --cli-jsonInput=request.json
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
  items.[N].permissions.[N]
    array<string>    权限
  items.[N].id
    integer    产品ID
  items.[N].product_serial
    string    产品唯一序列（系统唯一值，用于MQS的TOPIC中标记产品）
  items.[N].app_id
    string    应用ID
  items.[N].name
    string    产品名称，创建产品时租户内唯一，长度最大64，仅支持中文，英文字母，数字，下划线和中划线
  items.[N].manufacturer_id
    string    产品供应商ID
  items.[N].manufacturer_name
    string    厂商名称
  items.[N].model
    string    产品型号
  items.[N].product_type
    integer    产品类型，0-普通产品(不支持子设备) 1-网关产品
  items.[N].description
    string    产品描述，长度0-200
  items.[N].protocol_type
    integer    产品的协议类型 0-mqtt 2-modbus 4-opcua
  items.[N].device_type
    string    产品的设备类型（默认Default）
  items.[N].version
    string    产品版本
  items.[N].created_user.user_id
    string    用户ID
  items.[N].created_user.user_name
    string    用户名
  items.[N].last_updated_user.user_id
    string    用户ID
  items.[N].last_updated_user.user_name
    string    用户名
  items.[N].authentication.user_name
    string    一型一密/一机一密的用户名
  items.[N].authentication.password
    string    一型一密/一机一密的密码，输入要求：至少1个数字，1个大写字母，1个小写字母，1个特殊字符(~!@#$%^&*()-_=+|[{}];:<>/?)，长度8-32个字符
  items.[N].created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  items.[N].app_name
    string    应用名称
  items.[N].data_format
    integer    data_format 0-JSON 1-USER_DEFINED
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
