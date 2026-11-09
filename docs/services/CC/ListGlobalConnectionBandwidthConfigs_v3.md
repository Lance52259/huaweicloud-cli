# ListGlobalConnectionBandwidthConfigs

查询全域互联带宽租户配置信息。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC ListGlobalConnectionBandwidthConfigs/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  configs.size_range.[N].type
    string    描述计费类型，描述可选计费类型。
    取值范围：
        bwd: 按带宽计费
        95: 按传统型95计费
        95avr：日95计费
  configs.size_range.[N].min
    integer    全域互联带宽最小值，单位Mbit/s。
  configs.size_range.[N].max
    integer    全域互联带宽最大值，单位Mbit/s。
  configs.charge_mode.[N]
    array<string>    计费类型：
    - bwd: 按带宽计费
    - 95: 按传统型95计费
    - 95avr (日95计费)
  configs.services.[N]
    array<string>    支持服务实例类型：
    - CC: 云连接
    - GEIP: 全域弹性公网IP
    - GCN: 中心网络
    - GSN: 分支网络
  configs.gcb_type.[N]
    array<string>    支持的带宽类型：
    - TrsArea: 跨区带宽
    - Area: 大区带宽
    - SubArea: 区域带宽
    - Region: 城域带宽
  configs.ratio_95peak_plus
    integer    按增强型95计费保底消费百分比。
  configs.ratio_95peak_guar
    integer    按传统型95计费保底消费百分比。
  configs.crossborder
    boolean    是否已经完成跨境审批。
  configs.quotas.[N].quota
    integer    配额大小。
  configs.quotas.[N].used
    integer    已使用值。
  configs.quotas.[N].type
    string    配额类型。
    gcb.size：全域互联带宽大小
    gcb.count：全域互联带宽数量
  configs.sla_level.[N]
    array<string>    支持线路分级：
    - Pt: 铂金
    - Au: 金
    - Ag: 银
  configs.bind_limit
    integer    共享带宽允许绑定实例数量上限。
  configs.enable_area_bandwidth
    boolean    是否启用传统的大区带宽。
  configs.enable_change_95
    boolean    是否支持95转按需。
  configs.enable_spec_code
    boolean    是否支持多SKU产品功能。
  configs.ces_enabled
    boolean    是否支持CES监控。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": {
    "bind_limit": 200,
    "charge_mode": [
      "bwd",
      95,
      "95avr"
    ],
    "crossborder": false,
    "gcb_type": [
      "Region",
      "SubArea",
      "Area",
      "TrsArea"
    ],
    "quotas": [
      {
        "quota": 99999999,
        "type": "gcb.size",
        "used": 3451
      },
      {
        "quota": 10000,
        "type": "gcb.count",
        "used": 16
      }
    ],
    "ratio_95peak_guar": 0,
    "services": [
      "GEIP",
      "CC",
      "GCN",
      "GSN"
    ],
    "size_range": [
      {
        "max": 300,
        "min": 2,
        "type": "bwd"
      }
    ],
    "sla_level": [
      "Pt",
      "Au",
      "Ag"
    ]
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
