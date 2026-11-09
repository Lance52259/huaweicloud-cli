# UpdateBillingBandwidth

包周期全域公网带宽修改规格

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/geip/billing/internet-bandwidths/{{internet_bandwidth_id}}`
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
  --internet_bandwidth_id
    required    string    path    全域公网带宽的ID
  --internet_bandwidth.size
    required    integer    body    带宽大小（出云方向）
  --internet_bandwidth.billing_info
    optional    string    body    订单信息
  --internet_bandwidth.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.name
    optional    string    body    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP UpdateBillingBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP UpdateBillingBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "billing_info": "string",
      "description": "string",
      "name": "string",
      "size": 0
    }
  },
  "path": {
    "domain_id": "value",
    "internet_bandwidth_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP UpdateBillingBandwidth --cli-profile=profileName --cli-jsonInput=request.json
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
