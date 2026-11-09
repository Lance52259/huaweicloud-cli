# AssociateBandwidthPackage

将带宽包实例绑定到云连接实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}/associate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --bandwidth_package.resource_id
    required    string    body    带宽包实例绑定的资源ID。
  --bandwidth_package.resource_type
    required    string    body    带宽包实例绑定的资源类型。
    cloud_connection: 云连接实例。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC AssociateBandwidthPackage/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateBandwidthPackage/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_package": {
      "resource_id": "ff80808277f78bde0177f7da7ff40018",
      "resource_type": "cloud_connection"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "id": "ec3d671a-8427-4472-b57a-865079af7159"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC AssociateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  bandwidth_package.id
    string    实例ID。
  bandwidth_package.name
    string    实例名称。
  bandwidth_package.description
    string    实例描述。不支持 <>。
  bandwidth_package.domain_id
    string    实例所属账号ID。
  bandwidth_package.enterprise_project_id
    string    实例所属企业项目ID。
  bandwidth_package.project_id
    string    实例所属项目ID。
  bandwidth_package.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  bandwidth_package.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  bandwidth_package.resource_id
    string    带宽包实例绑定的资源ID。
  bandwidth_package.resource_type
    string    带宽包实例绑定的资源类型。
    cloud_connection: 云连接实例。
  bandwidth_package.local_area_id
    string    本端大区。云连接支持的大区有：
    - Chinese-Mainland（中国大陆）
    - Asia-Pacific（亚太）
    - Africa（非洲）
    - Western-Latin-America（拉美西）
    - Eastern-Latin-America（拉美东）
    - Northern-Latin-America（拉美北）
  bandwidth_package.remote_area_id
    string    对端大区。云连接支持的大区有：
    - Chinese-Mainland（中国大陆）
    - Asia-Pacific（亚太）
    - Africa（非洲）
    - Western-Latin-America（拉美西）
    - Eastern-Latin-America（拉美东）
    - Northern-Latin-America（拉美北）
  bandwidth_package.spec_code
    string    带宽包实例的规格编码。
  bandwidth_package.billing_mode
    integer    带宽包实例在大陆站或国际站的计费方式。
    1：大陆站包周期。
    2：国际站包周期。
    3：大陆站按需计费。
    4：国际站按需计费。
    5：大陆站按95方式计费。
    6：国际站按95方式计费。
    7：大陆站按日95方式计费。
    8：国际站按日95方式计费。
  bandwidth_package.tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  bandwidth_package.tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  bandwidth_package.status
    string    带宽包实例的状态。ACTIVE表示状态
  bandwidth_package.admin_state_up
    boolean    带宽包实例的管理状态。
  bandwidth_package.order_id
    string    带宽包实例的订单ID。
  bandwidth_package.product_id
    string    带宽包实例的产品ID。
  bandwidth_package.charge_mode
    string    带宽包实例的计费方式。
    bandwidth是按带宽计费。
  bandwidth_package.bandwidth
    integer    带宽包实例中的带宽值。
  bandwidth_package.interflow_mode
    string    互通类型:
    - Area: 大区互通
    - Region: 城域互通
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 5,
    "billing_mode": "5",
    "charge_mode": "bandwidth",
    "created_at": "2023-09-20T08:37:15Z",
    "description": "",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXXXX",
    "interflow_mode": "Area",
    "local_area_id": "Chinese-Mainland",
    "name": "test_bwp_name",
    "order_id": "",
    "product_id": "",
    "project_id": "XXX",
    "remote_area_id": "Chinese-Mainland",
    "resource_id": "XXX",
    "resource_type": "cloud_connection",
    "spec_code": "bandwidth.cmtocm",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:37:15Z"
  },
  "request_id": "39421c95a1d4308d964180f5d51d2f3c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
