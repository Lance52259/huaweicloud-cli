# ShowGlobalEip

查询全域弹性公网IP详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips/{{global_eip_id}}`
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
  --global_eip_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ShowGlobalEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowGlobalEip --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ShowGlobalEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip": {
    "access_site": "cn-south-odin",
    "associate_instance_info": null,
    "created_at": "2023-12-11T09:44:44Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen": false,
    "freezen_info": null,
    "geip_pool_name": "cn-south-odin",
    "global_connection_bandwidth_info": null,
    "id": "393f69a0-e007-45ee-89f0-872d11620f31",
    "internet_bandwidth_info": {
      "id": "63d8437d-e0b4-4704-967c-1bc74e5926ef",
      "size": 100
    },
    "ip_address": "10.83.68.92",
    "ip_version": 4,
    "ipv6_address": null,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "geip-f833",
    "polluted": false,
    "status": "idle",
    "tags": [
      {
        "key": "tag1",
        "value": "tom"
      }
    ],
    "updated_at": "2023-12-11T09:44:45Z"
  },
  "request_id": "da346cb858ae8d335a6f6b45edbc4836"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
