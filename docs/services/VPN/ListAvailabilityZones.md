# ListAvailabilityZones

查询VPN网关可用区

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-gateways/availability-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud VPN ListAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones
    string    可用区列表
  availability_zones.Professional1-NonFixedIP
    string    Professional1-NonFixedIP网关规格
  availability_zones.Professional1-NonFixedIP.er
    array    ER关联类型的可用区列表
  availability_zones.Professional1-NonFixedIP.vpc
    array    VPC关联类型的可用区列表
  availability_zones.Professional2-NonFixedIP
    string    Professional2-NonFixedIP网关规格
  availability_zones.Professional2-NonFixedIP.er
    array    ER关联类型的可用区列表
  availability_zones.Professional2-NonFixedIP.vpc
    array    VPC关联类型的可用区列表
  availability_zones.basic
    string    Basic网关规格
  availability_zones.basic.er
    array    ER关联类型的可用区列表
  availability_zones.basic.vpc
    array    VPC关联类型的可用区列表
  availability_zones.gm
    string    GM网关规格
  availability_zones.gm.er
    array    ER关联类型的可用区列表
  availability_zones.gm.vpc
    array    VPC关联类型的可用区列表
  availability_zones.professional1
    string    Professional1网关规格
  availability_zones.professional1.er
    array    ER关联类型的可用区列表
  availability_zones.professional1.vpc
    array    VPC关联类型的可用区列表
  availability_zones.professional2
    string    professional2网关规格
  availability_zones.professional2.er
    array    ER关联类型的可用区列表
  availability_zones.professional2.vpc
    array    VPC关联类型的可用区列表
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": {
    "Professional1-NonFixedIP": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "Professional2-NonFixedIP": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "basic": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "gm": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "professional1": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    },
    "professional2": {
      "er": [
        "string"
      ],
      "vpc": [
        "string"
      ]
    }
  },
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
