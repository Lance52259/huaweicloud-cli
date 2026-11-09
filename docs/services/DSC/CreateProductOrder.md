# CreateProductOrder

根据计费方式、计费周期等信息进行实例下单

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/period/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charging_mode
    required    integer    body    计费模式，0：包周期计费，1：按需计费，2：一次性计费
  --cloud_service_type
    required    string    body    云服务类型
  --period_num
    required    integer    body    订购周期数目
  --period_type
    required    integer    body    订购周期类型，2：月，3：年
  --product_infos.[N].cloud_service_type
    required    string    body    云服务类型
  --product_infos.[N].product_id
    required    string    body    产品ID
  --product_infos.[N].resource_size
    required    integer    body    产品支持的数据库数量，或者支持obs的扫描量
  --product_infos.[N].resource_size_measure_id
    required    integer    body    资源容量度量标识，枚举值举例如下：15：mbps（购买带宽时使用），17：gb（购买云硬盘时使用），14：个/次
  --product_infos.[N].resource_spec_code
    required    string    body    产品编码
  --product_infos.[N].resource_type
    required    string    body    资源类型
  --region_id
    required    string    body    当前项目所在region的id，如：xx-xx-1。
  --zone
    required    string    body    所属国家区域
  --composite_product_id
    optional    string    body    组合套餐ID
  --discount_id
    optional    string    body    折扣ID
  --is_auto_renew
    optional    integer    body    是否自动续费
  --product_infos.[N].all_resource_names.[N]
    optional    array<string>    body    资源名称列表
  --product_infos.[N].display_id
    optional    string    body    展示ID
  --product_infos.[N].product_spec_desc
    optional    string    body    产品规格描述
  --product_infos.[N].resource_name
    optional    string    body    资源名称
  --product_infos.[N].usage_factor
    optional    string    body    已使用系数
  --product_infos.[N].usage_measure_id
    optional    integer    body    已使用容量度量标识
  --product_infos.[N].usage_value
    optional    number    body    已使用值
  --promotion_activity_id
    optional    string    body    促销ID
  --promotion_info
    optional    string    body    促销信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DSC CreateProductOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateProductOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "composite_product_id": "string",
    "discount_id": "string",
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "all_resource_names": [
          {}
        ],
        "cloud_service_type": "string",
        "display_id": "string",
        "product_id": "string",
        "product_spec_desc": "string",
        "resource_name": "string",
        "resource_size": 0,
        "resource_size_measure_id": 0,
        "resource_spec_code": "string",
        "resource_type": "string",
        "usage_factor": "string",
        "usage_measure_id": 0,
        "usage_value": 0
      }
    ],
    "promotion_activity_id": "string",
    "promotion_info": "string",
    "region_id": "string",
    "zone": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DSC CreateProductOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "xxxxxxxxxxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
