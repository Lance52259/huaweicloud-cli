# CreateInstance

创建云堡垒机实例。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cbs/instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    创建云堡垒机所在的可用分区，需要指定可用分区名称。(主备模式是作为主机可用区)
    
    可参考接口"获取服务可用区"获取
  --charging_mode
    required    integer    body    计费模式。
    - 0 包周期计费。
  --instance_name
    required    string    body    云堡垒机实例名称，取值范围：
    
    只能由中文字符、英文字母、数字及“_”、“-”组成，且长度为[1-64]个字符。
    
    例如：CBH-6b8e
  --network.security_groups.[N].id
    required    string    body    云堡垒机实例安全组ID，字母数字下划线连接符组成。
  --network.subnet_id
    required    string    body    子网ID，字母数字下划线连接符组成。
  --network.vpc_id
    required    string    body    待创建云服务器所属虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。
    
    VPC的ID可以从控制台或者参考《虚拟私有云接口参考》的“查询VPC”章节获取。
    
    例如：03211ecf-xxxx-4306-xxxx-6e939bfxxxxx
  --password
    required    string    body    堡垒机实例前端登录密码。
    
    密码规则：8-32位、不能包含amdin或nidma及其大写形式、必须包含大小写数字特殊字符（!@$%^-_=+[{}]:,./?~#*）四种类型中的三种、不能包含超过2个连续的相同字符（区分大小写）。
  --region
    required    string    body    创建云堡垒机实例所在局点ID。
    
    
    可参考接口"查询云堡垒机规格信息"获取
  --specification
    required    string    body    待创建云堡垒机规格ID，例如：
    - cbh.basic.50
    - cbh.enhance.50
    
    可参考接口"查询云堡垒机规格信息"获取。
  --attach_disk_size
    optional    integer    body    附加磁盘大小。单位TB
    
    > 说明：
    附加磁盘和规格自带磁盘大小合起来不能超过300TB。
  --enterprise_project_id
    optional    string    body    企业项目ID。
    
    默认值为“0”。
  --ipv6_enable
    optional    boolean    body    云堡垒机实例是否支持IPV6。
    
    默认值为“false”。
  --is_auto_pay
    optional    integer    body    是否自动支付，下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。
    - 1：是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)
    - 0：否（需要客户手动去支付，客户可以选择折扣和优惠券。）
    
    默认值为“0”
  --is_auto_renew
    optional    integer    body    是否自动续订。
    - 1，自动续订
    - 0，不自动续订
    
    默认值为“0”
  --network.private_ip.floating_ip
    optional    string    body    浮动IP地址。
  --network.private_ip.ip
    optional    string    body    私网IP地址。
  --network.private_ip.slave_ip
    optional    string    body    备机私网IP地址。
  --network.public_ip.id
    optional    string    body    弹性IP和EIP只能有一个，弹性IP或EIP的ID。
  --network.public_ip.public_eip
    optional    string    body    弹性IP地址。
  --period_num
    optional    integer    body    订购周期数。（包周期模式必传）
    - period_type=2（周期类型为月），取值范围[1，9]
    - periodType=3（周期类型为年），取值范围[1，10]
  --period_type
    optional    integer    body    订购周期类型。（包周期模式必传）
    - 2：月
    - 3：年
  --slave_availability_zone
    optional    string    body    创建云堡垒机备机所在的可用分区，需要指定可用分区名称。(只创建单机时不传此字段)。
    
    可参考接口"获取服务可用区"获取
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
```

## 请求示例

1. 执行 `hcloud CBH CreateInstance/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH CreateInstance/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attach_disk_size": 1,
    "availability_zone": "value",
    "charging_mode": 1,
    "enterprise_project_id": "value",
    "instance_name": "value",
    "ipv6_enable": true,
    "is_auto_pay": 1,
    "is_auto_renew": 1,
    "network": {
      "private_ip": {
        "floating_ip": "value",
        "ip": "value",
        "slave_ip": "value"
      },
      "public_ip": {
        "id": "value",
        "public_eip": "value"
      },
      "security_groups": [
        {
          "id": "value"
        }
      ],
      "subnet_id": "value",
      "vpc_id": "value"
    },
    "password": "value",
    "period_num": 1,
    "period_type": 1,
    "region": "value",
    "slave_availability_zone": "value",
    "specification": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH CreateInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS22xxx82xx5AssGxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
