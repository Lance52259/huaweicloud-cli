# CreateBillingBandwidth

仅订购回调,不开放给最终租户。在订购接口请求参数中传递云服务的订购回调URL到cloudServiceEndpoint,提权调用

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/billing/internet-bandwidths/batch-create`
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
  --internet_bandwidth.size
    required    integer    body    全域公网带宽大小（出云方向）
  --internet_bandwidth.batch_ids.[N]
    optional    array<string>    body    全域公网带宽ID
  --internet_bandwidth.billing_info
    optional    string    body    订单信息
  --internet_bandwidth.charge_mode
    optional    string    body    计费模式
  --internet_bandwidth.count
    optional    integer    body    批创个数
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
  --internet_bandwidth.id
    optional    string    body    全域公网带宽ID
  --internet_bandwidth.ingress_size
    optional    integer    body    全域公网带宽大小（入云方向）
  --internet_bandwidth.name
    optional    string    body    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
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

执行 `hcloud GEIP CreateBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CreateBillingBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "access_site": "string",
      "batch_ids": [
        {}
      ],
      "billing_info": "string",
      "charge_mode": "string",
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
      "id": "string",
      "ingress_size": 0,
      "isp": "string",
      "name": "string",
      "size": 0,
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
hcloud GEIP CreateBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId
    string    查询结果ID。fulfillmentMode为JOB时必选。
    没有‘jobId’的云服务，操作结果异步查询场景中，由云服务提供自己的某个ID映射为‘jobID’（云运营会将该ID当做jobId）；云运营系统发起云服务操作时，云服务将这个映射的ID返回给云运营系统。后续云运营系统根据映射的ID，来查询云服务操作结果。
    一个请求，如果多次触发，云服务需要保证业务幂等性（云运营会在此接口调用的header中携带业务幂等性标识Service-Transaction-Id，同一个Service-Transaction-Id的接口调用，多次触发，云服务返回相同jobId），即仅仅只会执行一次业务请求、或者多次业务请求的执行效果一致。
  getJobEndpoint
    string    Job查询接口URL（不包括method）：该URL对应的接口为2.1“云服务操作结果异步查询”接口。
    fulfillmentMode为JOB时必选。
    云运营平台CBC获取到JobId后，会使用“getJobEndpoint”当做URL，调用云服务，查询获取Job结果。
  maxProvisionTime
    integer    在线开通最大时间;在“maxProvisionTime”时间范围内，云运营平台CBC会周期性的查询云服务开通结果；超过“maxProvisionTime”，还没有开通成功，CBC会发失败工单，人工去分析处理。
    单位：分钟。
    如果为空，CBC默认为2小时。
    取值范围（0,43200]，即30天。
  minProvisionTime
    integer    开通最小时间（云服务最快开通时长，或一般开通时长）。云运营 平台获取到JobId后，经过“minProvisionTime”时间后，才来查询获取云服务开通结果。如果为空，云运营平台获取到JobId后，就去查询云服务开通结果。
    单位：分钟。
    取值范围：(0, 43200)。
    minProvisionTime <maxProvisionTime；若minProvisionTime>=maxProvisionTime时，报错。
  periodicQueryTime
    integer    Job周期性查询时间。云运营平台会使用getJobEndpoint(Job查询接口)、每隔“periodicQueryTime”时间去查询云服务开通结果。
    单位：分钟。
    如果为空，则使用CBC默认的间隔时间（1分钟，2分钟，4分钟……15分钟）来查询云服务开通结果。
    取值范围：(0, 43200)，periodicQueryTime <maxProvisionTime；若periodicQueryTime >=maxProvisionTime时，报错。
    取值建议：如果开通时长是“小时”级，周期查询间隔时间可为“分钟”级；如果开通时长是“天”级，周期查询间隔时间可为“小时”级。避免周期查询太频繁，造成查询压力太大，影响其他交易场景；也避免周期查询间隔太长，造成很长间隔时间才能获取到开通结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "getJobEndpoint": "string",
  "jobId": "string",
  "maxProvisionTime": 0,
  "minProvisionTime": 0,
  "periodicQueryTime": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
