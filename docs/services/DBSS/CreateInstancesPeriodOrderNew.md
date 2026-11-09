# CreateInstancesPeriodOrderNew

包年包月计费模式创建审计实例

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/charge/period/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    云服务器对应可用分区信息。(两个主备分区，中间用“,”分隔，例如az1.dc1,az2.dc2)。
  --charging_mode
    required    integer    body    计费模式：
    - 0：包周期计费
    - 1：按需计费
  --cloud_service_type
    required    string    body    服务类型：
    - hws.service.type.dbss: 数据库审计
  --flavor_ref
    required    string    body    云服务器使用的规格ID
  --is_auto_renew
    required    integer    body    自动续费
    - 1：自动续费
    - 0：不自动续费
  --name
    required    string    body    实例名称。取值范围：
    - 只能由中文字符、英文字母、数字、下划线、中划线组成，且长度小于等于64个字符。
  --nics.[N].subnet_id
    required    string    body    网卡对应的子网ID
  --period_num
    required    integer    body    订购周期数
  --period_type
    required    integer    body    -订购周期类型
    - 0：天
    - 1：周
    - 2：月
    - 3：年
    - 4：小时
    - 5：绝对时间
  --product_infos.[N].cloud_service_type
    required    string    body    服务类型：
    - hws.service.type.dbss: 数据库审计
  --product_infos.[N].product_id
    required    string    body    产品ID
  --product_infos.[N].resource_spec_code
    required    string    body    资源规格：
    - dbss.bypassaudit.low：基础版
    - dbss.bypassaudit.medium：高级版
    - dbss.bypassaudit.high：专业版
  --product_infos.[N].resource_type
    required    string    body    资源类型:
    - hws.resource.type.dbss：数据库审计
  --region
    required    string    body    云服务器所在区域ID
  --security_groups.[N].id
    required    string    body    云服务器对应的安全组ID，会对创建云服务器中配置的网卡生效
  --subscription_num
    required    integer    body    订购数量：
    DBSS只支持订购1套，不支持多套
  --vpc_id
    required    string    body    虚拟私有云的ID
  --comment
    optional    string    body    备注信息
  --enterprise_project_id
    optional    string    body    企业项目ID。对接EPS必输。
  --nics.[N].ip_address
    optional    string    body    IP地址，不填或空字符串为自动分配
  --product_infos.[N].product_spec_desc
    optional    string    body    产品规格描述。json字符串格式 ：{"specDesc":{"zh-cn":{"key1":"value1"},"en-us":{"key1":"value1"}}}
  --promotion_info
    optional    string    body    折扣信息
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS CreateInstancesPeriodOrderNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS CreateInstancesPeriodOrderNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az1.dc1",
    "charging_mode": 0,
    "cloud_service_type": "hws.service.type.dbss",
    "comment": "period-create",
    "enterprise_project_id": "string",
    "flavor_ref": "s2.xlarge.2",
    "is_auto_renew": 0,
    "name": "period",
    "nics": [
      {
        "ip_address": "string",
        "subnet_id": "d13adb5e-be13-4c5b-97ee-30e2bfa7d35c"
      }
    ],
    "period_num": 3,
    "period_type": 2,
    "product_infos": [
      {
        "cloud_service_type": "hws.service.type.dbss",
        "product_id": "00301-123210-0--0",
        "product_spec_desc": "string",
        "resource_spec_code": " dbss.oracle_audit.low",
        "resource_type": "hws.resource.type.dbss"
      }
    ],
    "promotion_info": "string",
    "region": "southchina",
    "security_groups": [
      {
        "id": "8c7bbdbe-6b32-4ad3-8c78-63076db20817"
      }
    ],
    "subscription_num": 1,
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "1e521e76-ea11-4f8c-a3a4-b93f31c775e4"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS CreateInstancesPeriodOrderNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    描述
  code
    string    返回码
  order_id
    string    订单ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0",
  "description": "Success",
  "order_id": "CS1710190909OGQIS"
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
