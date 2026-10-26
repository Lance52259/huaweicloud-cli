# CreateRoutingInfo

Create route

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/routes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cluster_id
    required    string    body    cce集群id
  --endpoint_id
    required    string    body    endpoint空间id
  --route_type
    required    string    body    路由的类型，包括dashboard、notebook、sparkUI、sparkHistory等
  --service_domain_name
    required    string    body    一个k8s的Service的访问域名
  --service_port
    required    integer    body    容器通过service暴露的端口
  --vpcep_ip
    required    string    body    连接资源租户cce的vpcep ip
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp CreateRoutingInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp CreateRoutingInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id": "value",
    "endpoint_id": "value",
    "route_type": "value",
    "service_domain_name": "value",
    "service_port": 1,
    "vpcep_ip": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp CreateRoutingInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
