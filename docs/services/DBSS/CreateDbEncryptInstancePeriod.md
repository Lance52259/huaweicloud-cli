# CreateDbEncryptInstancePeriod

按包周期方式购买数据库加密实例

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/db-encrypt/charge/period/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_nums
    required    integer    body    资产数量
  --availability_zone
    required    string    body    可用分区
  --charging_mode
    required    integer    body    计费模式
  --cloud_service_type
    required    string    body    服务类型
  --deploy_mode
    required    string    body    实例部署方式，默认为云上
    - CLOUD：云上
    - OUTSIDE：云外
  --enterprise_project_id
    required    string    body    企业项目ID
  --flavor_ref
    required    string    body    ECS规格ID
  --hx_password
    required    string    body    前端登录密码
  --image_business_type
    required    integer    body    镜像业务类型
  --is_auto_renew
    required    integer    body    自费续费 
    - 1：自动 
    - 0：不自动
  --name
    required    string    body    实例名称
  --period_num
    required    integer    body    订购周期数目
  --period_type
    required    integer    body    订购周期类型
  --subscription_num
    required    integer    body    订购数量，当前仅支持1台
  --vpc_id
    required    string    body    VPC ID
  --comment
    optional    string    body    备注信息
  --composite_product_id
    optional    string    body    组合套餐
  --discount_id
    optional    string    body    折扣ID
  --nics.[N].ip_address
    optional    string    body    IP地址，不填或空字符串为自动分配
  --nics.[N].subnet_id
    optional    string    body    子网ID
  --outside_ins_config.master_node_ip
    optional    string    body    主节点IP
  --outside_ins_config.slave_node_ip
    optional    string    body    从节点IP
  --outside_ins_config.virtual_ip
    optional    string    body    虚拟IP
  --product_infos.[N].all_resource_names.[N]
    optional    array<string>    body    所有资源名称
  --product_infos.[N].cloud_service_type
    optional    string    body    云服务类型
  --product_infos.[N].display_id
    optional    string    body    显示ID
  --product_infos.[N].product_id
    optional    string    body    产品ID
  --product_infos.[N].product_spec_desc
    optional    string    body    产品规格描述
  --product_infos.[N].resource_name
    optional    string    body    资源名称
  --product_infos.[N].resource_spec_code
    optional    string    body    资源规格
  --product_infos.[N].resource_type
    optional    string    body    资源类型:
    - hws.resource.type.dbss：数据库审计
  --promotion_activity_id
    optional    string    body    促销ID
  --promotion_info
    optional    string    body    折扣信息
  --public_ip.eip.bandwidth.chargemode
    optional    string    body    计费类型
  --public_ip.eip.bandwidth.productid
    optional    string    body    带宽对应产品ID
  --public_ip.eip.bandwidth.sharetype
    optional    string    body    共享类型，目前仅支持PER
  --public_ip.eip.bandwidth.size
    optional    integer    body    带宽，按需1-100M，包年包月1-300M
  --public_ip.eip.ipproductid
    optional    string    body    IP产品ID
  --public_ip.eip.iptype
    optional    string    body    EIP类型
  --public_ip.id
    optional    string    body    IP地址ID
  --region_id
    optional    string    body    区域ID
  --security_groups.[N].id
    optional    string    body    安全组ID
  --tags.[N].key
    optional    string    body    标签KEY
  --tags.[N].value
    optional    string    body    标签VALUE
```

## 请求示例

1. 执行 `hcloud DBSS CreateDbEncryptInstancePeriod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS CreateDbEncryptInstancePeriod --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_nums": 1,
    "availability_zone": "value",
    "charging_mode": 1,
    "cloud_service_type": "value",
    "comment": "value",
    "composite_product_id": "value",
    "deploy_mode": "value",
    "discount_id": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "value",
    "hx_password": "value",
    "image_business_type": 1,
    "is_auto_renew": 1,
    "name": "value",
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "outside_ins_config": {
      "master_node_ip": "value",
      "slave_node_ip": "value",
      "virtual_ip": "value"
    },
    "period_num": 1,
    "period_type": 1,
    "product_infos": [
      {
        "all_resource_names": [
          {}
        ],
        "cloud_service_type": "value",
        "display_id": "value",
        "product_id": "value",
        "product_spec_desc": "value",
        "resource_name": "value",
        "resource_spec_code": "value",
        "resource_type": "value"
      }
    ],
    "promotion_activity_id": "value",
    "promotion_info": "value",
    "public_ip": {
      "eip": {
        "bandwidth": {
          "chargemode": "value",
          "productid": "value",
          "sharetype": "value",
          "size": 1
        },
        "ipproductid": "value",
        "iptype": "value"
      },
      "id": "value"
    },
    "region_id": "value",
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "subscription_num": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS CreateDbEncryptInstancePeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    返回码
  description
    string    描述信息
  order_id
    string    订单ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0",
  "description": "Success",
  "order_id": "CS250825171489W7N"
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
### 错误响应示例（HTTP 401）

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
