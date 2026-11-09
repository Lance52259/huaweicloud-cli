# CreateVpcRoute

创建路由

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/vpc/routes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --route.destination
    required    string    body    路由目的地址CIDR，如192.168.200.0/24。
  --route.nexthop
    required    string    body    功能说明：路由下一跳
    
    取值范围：如果type为peering类型，则nexthop为peering的ID
  --route.type
    required    string    body    功能说明：路由类型
    
    取值范围：peering
  --route.vpc_id
    required    string    body    请求添加路由的VPC ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC CreateVpcRoute/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateVpcRoute/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "route": {
      "destination": "192.168.200.0/24",
      "nexthop": "bdc3126d-d624-4752-9e5c-9d34eb7f0eb4",
      "type": "peering",
      "vpc_id": "a7dea4c9-21db-4640-aaca-da0209c9ad62"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC CreateVpcRoute/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  route.id
    string    路由ID
  route.destination
    string    路由目的地址CIDR，如192.168.200.0/24。
  route.nexthop
    string    功能说明：路由下一跳
    取值范围：如果type为peering类型，则nexthop为peering的ID
  route.type
    string    功能说明：路由类型
    取值范围：peering
  route.vpc_id
    string    请求添加路由的VPC ID
  route.tenant_id
    string    项目ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "route": {
    "destination": "192.168.200.0/24",
    "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
    "nexthop": "60c809cb-6731-45d0-ace8-3bf5626421a9",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "type": "peering",
    "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
