# CreateProductOrder

根据计费方式、计费周期等信息进行实例下单

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/period/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DSC CreateProductOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateProductOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charging_mode": 1,
    "cloud_service_type": "value",
    "composite_product_id": "value",
    "discount_id": "value",
    "is_auto_renew": 1,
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
        "resource_size": 1,
        "resource_size_measure_id": 1,
        "resource_spec_code": "value",
        "resource_type": "value",
        "usage_factor": "value",
        "usage_measure_id": 1,
        "usage_value": 1
      }
    ],
    "promotion_activity_id": "value",
    "promotion_info": "value",
    "region_id": "value",
    "zone": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateProductOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
