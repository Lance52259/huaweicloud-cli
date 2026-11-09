# NeutronUpdateRouter

更新路由器。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/routers/{{router_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --router_id
    required    string    path    路由器ID
  --router.admin_state_up
    optional    boolean    body    功能说明：资源的管理状态。
    取值范围：true、false
    约束：只支持true
  --router.external_gateway_info.network_id
    optional    string    body    外部网络的ID。
    外部网络的信息请通过GET /v2.0/networks?router:external=True或neutron net-external-list方式查询。
  --router.name
    optional    string    body    功能说明：路由器的名称。
    取值范围：0-64个字符，仅支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
    约束：如果name非空，则name不能重复。
  --router.routes.[N].destination
    optional    string    body    功能说明：路由目的地
    取值范围：IP地址段
    约束：仅支持配置默认路由，且其取值只能是0.0.0.0/0
  --router.routes.[N].nexthop
    optional    string    body    功能说明：路由下一跳IP地址
    取值范围：ipv4地址格式
    约束：nexthop仅支持所关联的子网范围内IP地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC NeutronUpdateRouter/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronUpdateRouter/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "router": {
      "admin_state_up": true,
      "external_gateway_info": {
        "network_id": "string"
      },
      "name": "string",
      "routes": [
        {
          "destination": "string",
          "nexthop": "string"
        }
      ]
    }
  },
  "path": {
    "router_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC NeutronUpdateRouter/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  router.admin_state_up
    boolean    功能说明：资源的管理状态。只支持true。
    取值范围：true、false
    约束：只支持true
  router.external_gateway_info.enable_snat
    boolean    功能说明：是否启用SNAT
    取值范围：true、false；默认为false。
  router.external_gateway_info.network_id
    string    外部网络的ID。
  router.id
    string    路由器ID
  router.name
    string    功能说明：路由器的名称
    取值范围：0-64个字符，仅支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
    约束：如果name非空，则name不能重复。
  router.routes.[N].destination
    string    功能说明：路由目的地
    取值范围：IP地址段
    约束：仅支持配置默认路由，且其取值只能是0.0.0.0/0
  router.routes.[N].nexthop
    string    功能说明：路由下一跳IP地址
    取值范围：ipv4地址格式
    约束：nexthop仅支持所关联的子网范围内IP地址
  router.status
    string    功能说明：路由器的状态
    取值范围：ACTIVE， DOWN，ERROR
  router.tenant_id
    string    项目ID
  router.project_id
    string    项目ID
  router.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  router.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "router": {
    "admin_state_up": true,
    "external_gateway_info": {
      "enable_snat": false,
      "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
    },
    "id": "f5dbdfe0-86f9-4b0a-9a32-6be143f0a076",
    "name": "router-220",
    "routes": [],
    "status": "ACTIVE",
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
