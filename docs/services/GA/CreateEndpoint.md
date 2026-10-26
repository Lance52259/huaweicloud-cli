# CreateEndpoint

创建终端节点。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/endpoint-groups/{{endpoint_group_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_group_id
    required    string    path    终端节点组ID。
  --endpoint.ip_address
    required    string    body    IP地址。
  --endpoint.resource_id
    required    string    body    对应后端资源的ID，比如EIP的ID。
  --endpoint.resource_type
    required    string    body    终端节点类型，取值范围:
    - EIP：本账号中的弹性公网IP
    - ECS：本账号中私网ECS实例
    - ELB：本账号中私网ELB实例
    - CUSTOM_IP：云外公网IP
    - CUSTOM_DOMAIN_NAME：云外公网域名
    - CUSTOM_EIP：本Region的弹性公网IP
  --endpoint.weight
    optional    integer    body    终端节点权重。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint": {
      "ip_address": "value",
      "resource_id": "value",
      "resource_type": "value",
      "weight": 1
    }
  },
  "path": {
    "endpoint_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "endpoint": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "health_state": "HEALTHY",
    "id": "0aa23a52-1ac2-4a2d-8dfa-1e11cb26079d",
    "ip_address": "208.182.11.121",
    "resource_id": "08155cd2-5897-49be-933f-eec757fd4010",
    "resource_type": "EIP",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z",
    "weight": 10
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
