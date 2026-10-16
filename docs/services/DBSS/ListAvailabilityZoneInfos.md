# ListAvailabilityZoneInfos

查询可用区信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/dbss/audit/availability-zone`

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
hcloud DBSS ListAvailabilityZoneInfos --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  azs.[N].zone_name
    string    可用区名称
  azs.[N].zone_number
    integer    可用区编号
  azs.[N].az_type
    string    可用区类型
    - DEDICATED：大网
    - DEC：边缘小站
    - EDGE：专属
  azs.[N].alias
    string    可用区中文别名
  azs.[N].alias_us
    string    可用区英文别名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "azs": [
    {
      "alias": "可用区2",
      "alias_us": "AZ2",
      "az_type": "normal",
      "zone_name": "cn-north-7b",
      "zone_number": 2
    },
    {
      "alias": "可用区1",
      "alias_us": "AZ1",
      "az_type": "normal",
      "zone_name": "cn-north-7a",
      "zone_number": 1
    },
    {
      "alias": "可用区3",
      "alias_us": "AZ3",
      "az_type": "normal",
      "zone_name": "cn-north-7c",
      "zone_number": 3
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
