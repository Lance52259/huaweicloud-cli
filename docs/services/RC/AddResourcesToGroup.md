# AddResourcesToGroup

将一个或多个资源添加到资源组，需要当前用户有resourcecenter:group:addResource权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-center/groups/{{group_id}}/resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    资源组ID
  --resource_ids.[N]
    required    array<string>    body    资源标识列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RC AddResourcesToGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC AddResourcesToGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RC AddResourcesToGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N]
    array<string>    成功添加的资源列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "checksum": "6e0271b107b764b19acb235f45c0d852f72104fe1d4b32970686e7eae8e87bf4",
      "created": "2020-02-29T09:39:19Z",
      "ep_id": "0",
      "ep_name": "default",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
      "name": "elb-265a",
      "project_id": "05498e12458025102ff5c0061a584a9f",
      "project_name": "cn-north-4_region_service",
      "properties": {
        "admin_state_up": true,
        "created_at": "2020-02-29T09:39:19",
        "description": "",
        "enterprise_project_id": "0",
        "id": "3ccd9191-6a5e-4939-a971-4652db18b370",
        "listeners": [
          {
            "id": "37de3be0-1803-43e2-9bb5-243b4b30b771"
          }
        ],
        "name": "elb-265a",
        "operating_status": "ONLINE",
        "pools": [
          {
            "id": "a7ae4e7f-3e97-48ea-bdbc-334684aafac4"
          }
        ],
        "project_id": "05498e12458025102ff5c0061a584a9f",
        "provider": "vlb",
        "provisioning_status": "ACTIVE",
        "tags": [],
        "tenant_id": "05498e12458025102ff5c0061a584a9f",
        "updated_at": "2020-02-29T09:39:19",
        "vip_address": "192.168.1.127",
        "vip_port_id": "5968aa0e-df6a-42c8-adc3-af6acd482163",
        "vip_subnet_id": "4f91dfd8-cc4f-4c84-bbfd-8518e6b60cad"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "purchase_model": "free",
      "region_id": "cn-north-4",
      "tags": {},
      "type": "loadbalancers",
      "updated": "2020-02-29T09:39:19Z"
    },
    {
      "checksum": "2fa729ce34155377fe895ebd70e2523632ca34a7310d8a94e00a74b0d4f8ce76",
      "created": "2020-06-10T03:38:42Z",
      "ep_id": "0",
      "ep_name": "default",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "id": "274698f1-6ae5-4572-b026-edd5e3186343",
      "name": "listener-cfcc",
      "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
      "project_name": "cn-north-5",
      "properties": {
        "admin_state_up": true,
        "connection_limit": -1,
        "created_at": "2020-06-10T03:38:42",
        "default_pool_id": "524996fb-423e-46df-8ba4-cc00fb810cb8",
        "description": "",
        "http2_enable": false,
        "id": "274698f1-6ae5-4572-b026-edd5e3186343",
        "insert_headers": {
          "X-Forwarded-ELB-IP": false,
          "X-Forwarded-Host": true
        },
        "loadbalancers": [
          {
            "id": "eafba5b9-c67f-4f32-a820-4bc48c0474ee"
          }
        ],
        "name": "listener-cfcc",
        "project_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "protocol": "TCP",
        "protocol_port": 80,
        "sni_container_refs": [],
        "tags": [],
        "tenant_id": "39c2af998c334ed6bcbb75b27318f7b5",
        "updated_at": "2020-06-10T03:38:43"
      },
      "provider": "elb",
      "provisioning_state": "Succeeded",
      "purchase_model": "free",
      "region_id": "cn-north-5",
      "tags": {},
      "type": "listeners",
      "updated": "2020-06-10T03:38:43Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
