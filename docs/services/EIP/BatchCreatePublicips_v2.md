# BatchCreatePublicips

批量创建弹性公网IP

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/batchpublicips`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth.size
    required    integer    body    - 功能说明：带宽大小
    - 取值范围：默认1Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
    - 约束：share_type是PER，该参数必须带，如果share_type是WHOLE并且id有值，该参数会忽略。
    - 注意：调整带宽时的最小单位会根据带宽范围不同存在差异。
      - 小于等于300Mbit/s：默认最小单位为1Mbit/s。
      - 300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
      - 大于1000Mbit/s：默认最小单位为500Mbit/s。
  --enterprise_project_id
    required    string    body    企业项目id
  --publicip.type
    required    string    body    公网ip类型
  --publicip_number
    required    integer    body    批量创建EIP的个数
  --bandwidth.charge_mode
    optional    string    body    - 功能说明：按流量计费还是按带宽计费。其中IPv6国外默认是bandwidth，国内默认是traffic。取值为traffic，表示流量计费。
  --bandwidth.id
    optional    string    body    - 功能说明：带宽ID，创建WHOLE类型带宽的弹性公网IP时可以指定之前的共享带宽创建
    - 取值范围：WHOLE类型的带宽ID
  --bandwidth.name
    optional    string    body    - 功能说明：带宽名称
    - 取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    - 约束：如果share_type是PER，该参数必须带,如果share_type是WHOLE并且id有值，该参数会忽略。
  --bandwidth.share_type
    optional    string    body    - 功能说明：带宽类型
    - 取值范围：PER，WHOLE。其中IPv6暂不支持WHOLE类型带宽。
  --publicip.enterprise_project_id
    optional    string    body    企业项目id
  --publicip.id
    optional    string    body    指定id创建EIP
  --publicip.ip_version
    optional    string    body    公网EIP的版本，例如ipv4，ipv6，默认为ipv4
  --publicip.profile.order_id
    optional    string    body    订单id
  --publicip.profile.product_id
    optional    string    body    产品id
  --publicip.profile.region_id
    optional    string    body    局点id
  --publicip.profile.user_id
    optional    string    body    租户id
  --publicip.tags.[N]
    optional    array<string>    body    公网EIP标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EIP BatchCreatePublicips/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP BatchCreatePublicips/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "bandwidth",
      "id": "string",
      "name": "string",
      "share_type": "PER",
      "size": 5
    },
    "enterprise_project_id": "string",
    "publicip": {
      "enterprise_project_id": "string",
      "id": "string",
      "ip_version": "string",
      "profile": {
        "order_id": "string",
        "product_id": "string",
        "region_id": "string",
        "user_id": "string"
      },
      "tags": [
        {}
      ],
      "type": "5_bgp"
    },
    "publicip_number": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EIP BatchCreatePublicips/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    job_id，需要访问调用netAPI组件访问job执行情况。netAPI：/v1/{tenant_id}/jobs/{job_id}
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080828436722c0184cdb88e9200a5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
