# ShowProduct

查询产品详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --product_id
    required    integer    path    产品ID
```

## 请求示例

```bash
hcloud ROMA ShowProduct --cli-profile=profileName --project_id=value --instance_id=value --product_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N]
    array<string>    权限
  id
    integer    产品ID
  product_serial
    string    产品唯一序列（系统唯一值，用于MQS的TOPIC中标记产品）
  app_id
    string    应用ID
  name
    string    产品名称，创建产品时租户内唯一，长度最大64，仅支持中文，英文字母，数字，下划线和中划线
  manufacturer_id
    string    产品供应商ID
  manufacturer_name
    string    厂商名称
  model
    string    产品型号
  product_type
    integer    产品类型，0-普通产品(不支持子设备) 1-网关产品
  description
    string    产品描述，长度0-200
  protocol_type
    integer    产品的协议类型 0-mqtt 2-modbus 4-opcua
  device_type
    string    产品的设备类型（默认Default）
  version
    string    产品版本
  created_user.user_id
    string    用户ID
  created_user.user_name
    string    用户名
  last_updated_user.user_id
    string    用户ID
  last_updated_user.user_name
    string    用户名
  authentication.user_name
    string    一型一密/一机一密的用户名
  authentication.password
    string    一型一密/一机一密的密码，输入要求：至少1个数字，1个大写字母，1个小写字母，1个特殊字符(~!@#$%^&*()-_=+|[{}];:<>/?)，长度8-32个字符
  created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  app_name
    string    应用名称
  data_format
    integer    data_format 0-JSON 1-USER_DEFINED
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "a1503e51-46f7-4d23-8617-7cb2d28dde98",
  "app_name": "app-link",
  "authentication": {
    "password": "********",
    "user_name": "4MjxbCl4q461"
  },
  "created_datetime": 1607481372416,
  "created_user": {
    "user_id": "6546435432432",
    "user_name": "user1"
  },
  "data_format": 0,
  "description": "opcua product",
  "device_type": "default",
  "id": 120671,
  "last_updated_user": {
    "user_id": "6546435432432",
    "user_name": "user1"
  },
  "manufacturer_id": "pro-opcua",
  "manufacturer_name": "pro-opcua",
  "model": "pro-opcua",
  "name": "pro-opcua",
  "permissions": [
    "read",
    "access",
    "delete",
    "modify"
  ],
  "product_serial": "Dd1bRt122894",
  "product_type": 0,
  "protocol_type": 4,
  "version": "version"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
