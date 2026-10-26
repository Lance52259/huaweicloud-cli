# EnrollResource

纳管资源。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/incorporate-manage
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/resource-lifecycle/v3.0/incorporate-manage`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resources.apply_time
    required    string    body    资源操作记录的时间。
  --resources.product_id
    required    string    body    资源所属产品ID。
  --resources.project_id
    required    string    body    Resource Set ID。
  --resources.region_id
    required    string    body    地域ID。
  --resources.resource_id
    required    string    body    资源ID。
  --resources.resource_name
    required    string    body    资源名称。
  --resources.resource_type
    required    string    body    资源类型。
  --resources.tenancy
    required    string    body    资源的过期时间。
  --resources.user_id
    required    string    body    资源操作者ID。
  --operate_type
    optional    string    body    操作类型。取值范围为:delete:删除。
  --quotas
    optional    string    body    配额信息，参数格式参考样例：project_id：资源空间ID available_zone：分区 resource：单位 used：总数 service_id：服务ID。
  --resources.az_id
    optional    string    body    可用分区ID。
  --resources.cloud_infra_id
    optional    string    body    云资源池ID，1~64位。
  --resources.extend_params
    optional    string    body    扩展参数，样例：{"server_id":"XXX"}。
  --resources.params
    optional    string    body    资源规格，若服务存在订单，可参考订单参数params字段，具体获取可调用北向接口订单详情接口（/rest/order/v3.0/orders/{order_id}）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS EnrollResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS EnrollResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "operate_type": "value",
    "quotas": "value",
    "resources": {
      "apply_time": "value",
      "az_id": "value",
      "cloud_infra_id": "value",
      "extend_params": "value",
      "params": "value",
      "product_id": "value",
      "project_id": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value",
      "resource_type": "value",
      "tenancy": "value",
      "user_id": "value"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS EnrollResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
