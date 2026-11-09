# CreateInstanceOrder

创建云堡垒机实例订单。(调用此接口前先调用创建云堡垒机实例接口)

- 云服务：CBH（CBH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cbs/period/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    required    integer    body    计费模式。
    - 0 包周期计费。
  --cloud_service_type
    required    string    body    云服务类型，默认填写“hws.service.type.cbh”。
  --instance_key
    required    integer    body    云堡垒机实例key。
  --period_num
    required    integer    body    订购周期数。
    - period_type=2（周期类型为月），取值范围[1，9]
    - periodType=3（周期类型为年），取值范围[1，10]
  --period_type
    required    integer    body    订购周期类型。
    - 2：月
    - 3：年
  --product_infos.[N].cloud_service_type
    required    string    body    云服务类型，填写“hws.service.type.cbh”。
  --product_infos.[N].product_id
    required    string    body    产品标识，通过订购询价接口获得。
  --product_infos.[N].resource_spec_code
    required    string    body    待创建云堡垒机规格ID，例如：
    - cbh.basic.50
    - cbh.enhance.50
    已上线的规格请参见《云堡垒机产品介绍》的[服务版本差异](https://support.huaweicloud.com/productdesc-cbh/cbh_01_0010.html)章节。
  --product_infos.[N].resource_type
    required    string    body    云堡垒机资源类型，填写“hws.resource.type.cbh.ins”。
  --region_id
    required    string    body    云堡垒机实例局点ID。
    可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取
  --subscription_num
    required    integer    body    订购数量。当前仅支持订购1个，填写默认值1。
  --is_auto_renew
    optional    integer    body    是否自动续订。
    - 1，自动续订
    - 0，不自动续订（默认）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBH CreateInstanceOrder/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH CreateInstanceOrder/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "instance_key": 0,
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "cloud_service_type": "string",
        "product_id": "string",
        "resource_spec_code": "string",
        "resource_type": "string"
      }
    ],
    "region_id": "string",
    "subscription_num": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBH CreateInstanceOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "order_id": "CS22121916213LOXW"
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
