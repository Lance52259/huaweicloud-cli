# SubscribeBillingBandwidth

创建包周期全域公网带宽的下订单接口（支持批量资源）,租户token调用

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/billing/internet-bandwidths/subscribe`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --internet_bandwidth.access_site
    required    string    body    接入点信息
  --internet_bandwidth.isp
    required    string    body    全域弹性公网IP所属线路
  --internet_bandwidth.period_param.period_num
    required    integer    body    付费周期
  --internet_bandwidth.period_param.period_type
    required    string    body    付费周期类型
  --internet_bandwidth.size
    required    integer    body    全域公网带宽大小（出云方向）
  --internet_bandwidth.charge_mode
    optional    string    body    计费模式
  --internet_bandwidth.count
    optional    integer    body    批创个数，限制最多100个
  --internet_bandwidth.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --internet_bandwidth.global_eip.access_site
    optional    string    body    接入点信息
  --internet_bandwidth.global_eip.count
    optional    integer    body    批创个数
  --internet_bandwidth.global_eip.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.global_eip.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --internet_bandwidth.global_eip.geip_pool_name
    optional    string    body    全域弹性公网IP池子名称
  --internet_bandwidth.global_eip.name
    optional    string    body    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --internet_bandwidth.global_eip.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --internet_bandwidth.global_eip.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --internet_bandwidth.global_eip_segment.access_site
    optional    string    body    接入点信息
  --internet_bandwidth.global_eip_segment.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.global_eip_segment.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --internet_bandwidth.global_eip_segment.geip_pool_name
    optional    string    body    全域弹性公网IP池子名称
  --internet_bandwidth.global_eip_segment.mask
    optional    integer    body    掩码长度。取值范围由GET /v3/{domain_id}/global-eip-segments/support-masks接口提供
  --internet_bandwidth.global_eip_segment.name
    optional    string    body    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --internet_bandwidth.global_eip_segment.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --internet_bandwidth.global_eip_segment.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --internet_bandwidth.ingress_size
    optional    integer    body    全域公网带宽大小（入云方向）
  --internet_bandwidth.name
    optional    string    body    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --internet_bandwidth.period_param.cloud_service_console_url
    optional    string    body    订单完成后的console跳转页面url
  --internet_bandwidth.period_param.expire_policy
    optional    string    body    到期策略。AUTO_RENEW-自动续订；TRANS_TO_DEMAND-到期转按需（默认）；TO_GRACE_PERIOD-到期进入宽限期/保留期
  --internet_bandwidth.period_param.is_auto_pay
    optional    boolean    body    是否支持自动扣费
  --internet_bandwidth.period_param.promotion_info
    optional    string    body    折扣信息
  --internet_bandwidth.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --internet_bandwidth.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --internet_bandwidth.type
    optional    string    body    全域公网带宽类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP SubscribeBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP SubscribeBillingBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "access_site": "string",
      "charge_mode": "bandwidth",
      "count": 0,
      "description": "string",
      "enterprise_project_id": "string",
      "global_eip": {
        "access_site": "string",
        "count": 0,
        "description": "string",
        "enterprise_project_id": "string",
        "geip_pool_name": "string",
        "name": "string",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ]
      },
      "global_eip_segment": {
        "access_site": "string",
        "description": "string",
        "enterprise_project_id": "string",
        "geip_pool_name": "string",
        "mask": 24,
        "name": "string",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ]
      },
      "ingress_size": 300,
      "isp": "string",
      "name": "string",
      "period_param": {
        "cloud_service_console_url": "string",
        "expire_policy": "AUTO_RENEW",
        "is_auto_pay": true,
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "size": 300,
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "string"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP SubscribeBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    本次请求的编号
  order_id
    string    订单ID
  resource_ids.[N]
    array<string>    公网带宽ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "order_id": "string",
  "request_id": "string",
  "resource_ids": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
