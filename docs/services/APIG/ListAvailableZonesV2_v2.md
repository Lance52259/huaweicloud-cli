# ListAvailableZonesV2

查询可用区信息

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/available-zones`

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
hcloud APIG ListAvailableZonesV2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_zones.[N].name
    string    可用区名称。
  available_zones.[N].id
    string    实例创建失败错误信息
  available_zones.[N].code
    string    可用区编码。
  available_zones.[N].port
    string    可用区端口号。
  available_zones.[N].local_name.en_us
    string    可用区英文名称。
  available_zones.[N].local_name.zh_cn
    string    可用区中文名称。
  available_zones.[N].specs.{*}
    boolean    可用区支持的实例规格。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "code": "xx-xxx-4a",
      "id": "effdcbc7d4d64a02aa1fa26b42f56533",
      "local_name": {
        "en_us": "AZ1",
        "zh_cn": "\u003cName_of_AZ1\u003e"
      },
      "name": "\u003cName_of_AZ1\u003e",
      "port": "8403",
      "specs": {
        "BASIC": true,
        "BASIC_IPV6": false,
        "ENTERPRISE": true,
        "ENTERPRISE_IPV6": false,
        "PLATINUM": true,
        "PLATINUM_IPV6": false,
        "PLATINUM_X2": false,
        "PLATINUM_X3": false,
        "PLATINUM_X4": false,
        "PLATINUM_X5": false,
        "PLATINUM_X6": false,
        "PLATINUM_X7": false,
        "PLATINUM_X8": false,
        "PROFESSIONAL": true,
        "PROFESSIONAL_IPV6": false,
        "TRIAL": true
      }
    },
    {
      "code": "xx-xxx-4b",
      "id": "a0865121f83b41cbafce65930a22a6e8",
      "local_name": {
        "en_us": "AZ2",
        "zh_cn": "\u003cName_of_AZ2\u003e"
      },
      "name": "\u003cName_of_AZ2\u003e",
      "port": "8404",
      "specs": {
        "BASIC": true,
        "BASIC_IPV6": true,
        "ENTERPRISE": true,
        "ENTERPRISE_IPV6": true,
        "PLATINUM": true,
        "PLATINUM_IPV6": false,
        "PLATINUM_X2": false,
        "PLATINUM_X3": false,
        "PLATINUM_X4": false,
        "PLATINUM_X5": false,
        "PLATINUM_X6": false,
        "PLATINUM_X7": false,
        "PLATINUM_X8": false,
        "PROFESSIONAL": true,
        "PROFESSIONAL_IPV6": true,
        "TRIAL": true
      }
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
