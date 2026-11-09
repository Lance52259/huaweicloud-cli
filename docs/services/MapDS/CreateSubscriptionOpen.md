# CreateSubscriptionOpen

用于开通云服务：云运营将云服务在下单时封装的接口URL和参数透传调用；
支持业务幂等性。
在CBC系统上云服务URL配置“云服务Job查询（开通）”。
参见 《云服务 公共接口说明书》‘订购回调’定义，用于CBC的定购回调。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/services/subscription`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --Service-Transaction-Id
    optional    string    header    业务幂等性参数
  --cbc_order_id
    required    string    body    向CBC获取的本次订单号
  --cbc_product_id
    required    string    body    CBC上该sku对应的productid
  --contact_name
    required    string    body    本次订单联系人姓名
  --coordinate_system
    required    integer    body    坐标系
    
    1.2000国家大地坐标系
    
    2.WGS－84坐标系（默认）
  --count
    required    number    body    购买的数量，也就是面积，单位平方KM
  --phone_num
    required    string    body    订单联系人手机号码
  --resource_spec_code
    required    string    body    产品CBC sku对应的speccode
  --resource_spec_code_prefix
    required    string    body    本次购买的资源typeCode前缀，忽略-10，-100的单位面积属性
  --resource_spec_name
    required    string    body    本次购买的资源specName
  --scenes
    required    integer    body    订单场景
    
    1-行政区域
    
    2-上传shp文件
  --sku_delivery_type
    required    integer    body    SKU交付类型
    1.光学（默认）
    2.多光谱
    3.夜光
    4.视频
    5.SAR
  --sku_name
    required    string    body    SKU名称
    
    Eg：
    
    两年存档影像-0.75M
    
    一年存档影像-0.75M
  --sku_resolution
    required    integer    body    SKU分辨率
    1-0.5M
    2-0.75M
    3-1.2M
    4-2M
    5-5M
    6-8M
  --sku_type
    required    integer    body    SKU类型，对应数据类型
    1.影像   
    
    2.地形
  --timeliness
    required    integer    body    时效
    
    1.现势（90天以内）
    
    2.一年存档
    
    3.两年存档
    
    4.三年存档
    
    5.预约拍摄
  --administrative_addr
    optional    string    body    行政区域地址内容，scenes参数为1时必选
  --description
    optional    string    body    订单描述信息
  --grid_size
    optional    integer    body    网格大小
    
    1：2.5M:
    
    2：5M
  --product_infos.[N].{*}
    optional    string    body    cbc product信息
  --schedule_time
    optional    string    body    预约拍摄时间参数
  --sku_advanced_accuracy
    optional    integer    body    高程精度
    1-5M
    2-10M
  --sku_ext_property
    optional    string    body    SKU扩展字段，预留字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MapDS CreateSubscriptionOpen --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS CreateSubscriptionOpen --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "administrative_addr": "安徽省安庆市大观区",
    "cbc_order_id": "CBCorderId",
    "cbc_product_id": "OFFI776630490946281472",
    "contact_name": "张无忌",
    "coordinate_system": 1,
    "count": 204,
    "description": "string",
    "grid_size": 0,
    "phone_num": "153xxxxxxxx",
    "product_infos": [
      {
        "{*}": "value"
      }
    ],
    "resource_spec_code": "B_T_S_G2.5M_E5M",
    "resource_spec_code_prefix": "hws.resource.type.remotesence",
    "resource_spec_name": "预约拍摄地形-网格大小2.5m高程精度5m 一次性",
    "scenes": 1,
    "schedule_time": "2022-9-22T22:22:22Z",
    "sku_advanced_accuracy": 1,
    "sku_delivery_type": 1,
    "sku_ext_property": "",
    "sku_name": "预约拍摄地形-网格大小2.5m，高程精度5m 一次性",
    "sku_resolution": 1,
    "sku_type": 1,
    "timeliness": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MapDS CreateSubscriptionOpen --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "c8060fe684414eac9acd9125b0143943",
  "result": {
    "data_list": [
      {
        "administrative_addr": "安徽省蚌埠市固镇县",
        "cbc_order_id": "CS2209161750IHT9H",
        "contact_name": "张三",
        "coordinate_system": 1,
        "count": 1363,
        "create_time": "2022-09-21T20:20:29Z",
        "delivery_time": "2022-09-21T20:20:29Z",
        "description": null,
        "domain_id": "06efbb8c1100d47c0f20c00d54efeba0",
        "domain_name": "IVS_workspace_fwx702831",
        "download_obs_link": null,
        "end_time": "2022-09-21T20:20:29Z",
        "grid_size": 1,
        "phone_num": "153xxxxxxxx",
        "process_time": "2022-09-21T20:20:29Z",
        "provider": 0,
        "resource_spec_code": "B_T_S_G2.5M_E5M",
        "resource_spec_name": "预约拍摄地形-网格大小2.5m，高程精度5m 一次性",
        "resource_type_code": "hws.resource.type.remotesence",
        "scenes": 0,
        "schedule_time": "",
        "shp_obs_link": null,
        "sku_advanced_accuracy": 0,
        "sku_delivery_type": 1,
        "sku_ext_property": "",
        "sku_name": "预约拍摄地形-网格大小2.5m，高程精度5m 一次性",
        "sku_resolution": 0,
        "sku_type": 2,
        "status": 0,
        "timeliness": 5,
        "uuid": "8371376157ee448ca3cd3c1817c427c4"
      }
    ],
    "total": 29
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
