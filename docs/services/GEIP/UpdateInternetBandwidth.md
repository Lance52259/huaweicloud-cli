# UpdateInternetBandwidth

更新全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/geip/internet-bandwidths/{{internet_bandwidth_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --internet_bandwidth_id
    required    string    path    -
  --internet_bandwidth.charge_mode
    optional    string    body    计费模式
  --internet_bandwidth.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --internet_bandwidth.ingress_size
    optional    integer    body    全域公网带宽大小（入云方向）
  --internet_bandwidth.name
    optional    string    body    - 功能说明：全域公网带宽名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --internet_bandwidth.size
    optional    integer    body    全域公网带宽大小（出云方向）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP UpdateInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP UpdateInternetBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "internet_bandwidth": {
      "charge_mode": "value",
      "description": "value",
      "ingress_size": 1,
      "name": "value",
      "size": 1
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
hcloud GEIP UpdateInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidth": {
    "access_site": "cn-south-odin",
    "charge_mode": "bandwidth",
    "created_at": "2023-12-11T09:15:00Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen_info": null,
    "id": "8efa2f2e-dc96-4bae-9323-ab5c472ad4bf",
    "ingress_size": 90,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "test",
    "ratio_95peak": 0,
    "size": 90,
    "status": "normal",
    "tags": [],
    "updated_at": "2023-12-11T09:21:59Z"
  },
  "request_id": "ef72b4af0a83461d13e2a45a2656b555"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
