# CreateSubscription

Console调用，创建云服务开通参数，进行云服务订购。后台调用CBC的订购接口。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/services/creation/{{order_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    path    订单ID，CBC订单号。
  --[N].administrative_addr
    optional    string    body    行政区域地址内容，scenes参数为1时必选
  --[N].cbc_order_id
    optional    string    body    向CBC获取的本次订单号
  --[N].cbc_product_id
    optional    string    body    CBC上该sku对应的productid
  --[N].contact_name
    optional    string    body    本次订单联系人姓名
  --[N].coordinate_system
    optional    integer    body    坐标系
    
    1.2000国家大地坐标系
    
    2.WGS－84坐标系（默认）
  --[N].count
    optional    number    body    购买的数量，也就是面积，单位平方KM
  --[N].description
    optional    string    body    订单描述信息
  --[N].grid_size
    optional    integer    body    网格大小
    
    1：2.5M:
    
    2：5M
  --[N].phone_num
    optional    string    body    订单联系人手机号码
  --[N].product_infos.[N].{*}
    optional    string    body    cbc product信息
  --[N].resource_spec_code
    optional    string    body    产品CBC sku对应的speccode
  --[N].resource_spec_code_prefix
    optional    string    body    本次购买的资源typeCode前缀，忽略-10，-100的单位面积属性
  --[N].resource_spec_name
    optional    string    body    本次购买的资源specName
  --[N].scenes
    optional    integer    body    订单场景
    
    1-行政区域
    
    2-上传shp文件
  --[N].schedule_time
    optional    string    body    预约拍摄时间参数
  --[N].sku_advanced_accuracy
    optional    integer    body    高程精度
    1-5M
    2-10M
  --[N].sku_delivery_type
    optional    integer    body    SKU交付类型
    1.光学（默认）
    2.多光谱
    3.夜光
    4.视频
    5.SAR
  --[N].sku_ext_property
    optional    string    body    SKU扩展字段，预留字段
  --[N].sku_name
    optional    string    body    SKU名称
    
    Eg：
    
    两年存档影像-0.75M
    
    一年存档影像-0.75M
  --[N].sku_resolution
    optional    integer    body    SKU分辨率
    1-0.5M
    2-0.75M
    3-1.2M
    4-2M
    5-5M
    6-8M
  --[N].sku_type
    optional    integer    body    SKU类型，对应数据类型
    1.影像   
    
    2.地形
  --[N].timeliness
    optional    integer    body    时效
    
    1.现势（90天以内）
    
    2.一年存档
    
    3.两年存档
    
    4.三年存档
    
    5.预约拍摄
```

## 请求示例

1. 执行 `hcloud MapDS CreateSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS CreateSubscription --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "administrative_addr": "value",
    "cbc_order_id": "value",
    "cbc_product_id": "value",
    "contact_name": "value",
    "coordinate_system": 1,
    "count": 1,
    "description": "value",
    "grid_size": 1,
    "phone_num": "value",
    "product_infos": [
      {
        "{*}": "value"
      }
    ],
    "resource_spec_code": "value",
    "resource_spec_code_prefix": "value",
    "resource_spec_name": "value",
    "scenes": 1,
    "schedule_time": "value",
    "sku_advanced_accuracy": 1,
    "sku_delivery_type": 1,
    "sku_ext_property": "value",
    "sku_name": "value",
    "sku_resolution": 1,
    "sku_type": 1,
    "timeliness": 1
  },
  "path": {
    "order_id": "value"
  }
}
```

```bash
hcloud MapDS CreateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "5f23bef7ecdf469c898155273b0872a0",
  "result": "CS2209161025J0AT1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
