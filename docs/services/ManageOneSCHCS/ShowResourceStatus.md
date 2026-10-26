# ShowResourceStatus

查询资源的详细信息。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/resource-lifecycle/v3.0/resources/status
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/resource-lifecycle/v3.0/resources/status`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_ids.[N]
    required    array<string>    body    资源ID列表。
  --cloud_infra_id
    optional    string    body    云资源池ID，最大长度128。
  --region_id
    optional    string    body    区域ID。
  --relation_resources
    optional    string    body    获取关联资源。
  --source
    optional    string    body    来源。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ShowResourceStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowResourceStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "region_id": "value",
    "relation_resources": "value",
    "resource_ids": [
      {}
    ],
    "source": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ShowResourceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": [
    {
      "az_id": "333444",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d1",
      "is_in_recyclebin": false,
      "product_id": "default_ecs_product",
      "region_id": "4434",
      "resource_name": "ECSTEST01",
      "resource_type": "string",
      "status": "normal",
      "tenancy": "2017-12-27 10:11:52"
    },
    {
      "az_id": "22222",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d2",
      "is_in_recyclebin": true,
      "product_id": "226fbe356b144051a4e7c93aad5ad8d2",
      "region_id": "121212",
      "resource_name": "ECSTEST02",
      "resource_type": "string",
      "status": "expired",
      "tenancy": "2017-12-27 10:11:52"
    },
    {
      "az_id": "444444",
      "cloud_infra_id": "034fbe356b144051a4e7c93aad5ad8d0",
      "create_time": "2017-11-27 10:11:52",
      "id": "096fbe356b144051a4e7c93aad5ad8d4",
      "is_in_recyclebin": false,
      "product_id": "226fbe356b144051a4e7c93aad5ad8d4",
      "region_id": "33333",
      "resource_name": "ECSTEST03",
      "resource_type": "string",
      "status": "deleted",
      "tenancy": "2017-12-27 10:11:52"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
