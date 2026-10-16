# UpdateProduct

修改产品信息

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}`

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
  --device_type
    required    string    body    产品的设备类型（默认Default Type）
  --manufacturer_id
    required    string    body    产品供应商ID，支持英文大小写，数字，下划线和中划线，长度2-50
  --manufacturer_name
    required    string    body    厂商名称，支持长度2-64
  --model
    required    string    body    产品型号，支持英文大小写，数字，下划线，中划线和空格(首尾空格会被忽略)，长度2-50
  --name
    required    string    body    产品名称，创建产品时租户内唯一，长度1-64，仅支持中文，英文字母，数字，下划线和中划线
  --description
    optional    string    body    产品描述，长度0-200
  --version
    optional    string    body    模型版本
```

## 请求示例

1. 执行 `hcloud ROMA UpdateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "device_type": "value",
    "manufacturer_id": "value",
    "manufacturer_name": "value",
    "model": "value",
    "name": "value",
    "version": "value"
  },
  "path": {
    "instance_id": "value",
    "product_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateProduct --cli-profile=profileName --cli-jsonInput=request.json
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
