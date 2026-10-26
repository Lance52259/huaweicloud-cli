# CreateGlobalConnectionBandwidth

创建全域互联带宽。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcb/gcbandwidths`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --globalconnection_bandwidth
    required    object    body    -
  --globalconnection_bandwidth.bordercross
    required    boolean    body    全域互联带宽跨境属性。
  --globalconnection_bandwidth.charge_mode
    required    string    body    功能说明：描述计费类型，描述可选计费类型。默认开放按带宽计费，传统95计费租户白名单控制。
    取值范围：
        bwd: 按带宽计费
        95: 按传统型95计费
        95avr: 按传统型日95计费
  --globalconnection_bandwidth.name
    required    string    body    实例名称。
  --globalconnection_bandwidth.size
    required    integer    body    功能说明：全域互联带宽实例中的带宽值大小，单位Mbit/s。
    取值范围：2-300Mbit/s
  --globalconnection_bandwidth.type
    required    string    body    功能说明：描述带宽类型，对应地理区间的城域、区域、大区、跨区四级：
    - TrsArea: 跨区带宽
    - Area: 大区带宽
    - SubArea: 区域带宽
    - Region: 城域带宽
  --globalconnection_bandwidth.description
    optional    string    body    实例描述。不支持 <>。
  --globalconnection_bandwidth.enterprise_project_id
    optional    string    body    实例所属企业项目ID。
  --globalconnection_bandwidth.local_area
    optional    string    body    功能说明：本端接入点，配合remote_area信息描述带宽实例应用的范围。
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点），站点编码通过接口获取，带宽类型为Region可不传，其他类型必传
  --globalconnection_bandwidth.remote_area
    optional    string    body    功能说明：远端接入点，配合local_area信息描述带宽实例应用的范围。
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点），站点编码通过接口获取，带宽类型为Region可不传，其他类型必传
  --globalconnection_bandwidth.sla_level
    optional    string    body    功能说明：描述网络等级，从高到低分为铂金、金、银。默认金，其余租户白名单控制。
    - Pt: 铂金
    - Au: 金
    - Ag: 银
  --globalconnection_bandwidth.spec_code_id
    optional    string    body    功能说明：线路规格编码UUID。
  --globalconnection_bandwidth.tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --globalconnection_bandwidth.tags.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateGlobalConnectionBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateGlobalConnectionBandwidth/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "globalconnection_bandwidth": {
      "bordercross": true,
      "charge_mode": "value",
      "description": "value",
      "enterprise_project_id": "value",
      "local_area": "value",
      "name": "value",
      "remote_area": "value",
      "size": 1,
      "sla_level": "value",
      "spec_code_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value"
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
hcloud CC CreateGlobalConnectionBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "globalconnection_bandwidth": {
    "binding_service": "CC",
    "bordercross": false,
    "charge_mode": "bwd",
    "created_at": "2024-01-24T08:26:41.914Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "enable_share": false,
    "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
    "frozen": false,
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "instances": [],
    "local_site_code": "site-def",
    "name": "name",
    "remote_site_code": "site-abc",
    "size": 100,
    "sla_level": "Au",
    "spec_code_id": "",
    "tags": [],
    "type": "Region",
    "updated_at": "2024-01-24T08:26:41.914Z"
  },
  "request_id": "1b90e4762e3090961a30ca3a712dc0ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
