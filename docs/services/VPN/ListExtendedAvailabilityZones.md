# ListExtendedAvailabilityZones

查询VPN网关可用区

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5.1/{{project_id}}/vpn-gateways/availability-zones`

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
hcloud VPN ListExtendedAvailabilityZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones
    array    可用区列表
  availability_zones.available_specs
    array    该可用区下可选的VPN网关规格组合
  availability_zones.available_specs.attachment_type
    string    关联模式
  availability_zones.available_specs.flavor
    string    VPN网关规格
  availability_zones.available_specs.ip_version
    string    网关的IP协议版本
  availability_zones.name
    string    可用区名称
  availability_zones.public_border_group
    string    公共边界组
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zones": [
    {
      "available_specs": [
        {
          "attachment_type": "string",
          "flavor": "string",
          "ip_version": "string"
        }
      ],
      "name": "string",
      "public_border_group": "string"
    }
  ],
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
