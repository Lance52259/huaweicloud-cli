# UpgradeInstanceSpec

修改实例规格

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`PUT /v2/aad/instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    body    实例id
  --upgrade_data.basic_bandwidth
    optional    string    body    保底带宽(G)
  --upgrade_data.basic_qps
    optional    integer    body    业务QPS(如果实例没购买过QPS，需要在页面上升级一次规格开通QPS，之后才可以通过接口修改规格)
  --upgrade_data.bind_domain_num
    optional    integer    body    域名数
  --upgrade_data.elastic_bandwidth
    optional    string    body    弹性带宽(G)
  --upgrade_data.elastic_service_bandwidth
    optional    integer    body    弹性业务带宽增加值
  --upgrade_data.elastic_service_bandwidth_type
    optional    integer    body    弹性业务带宽,0-关闭，3-月95
  --upgrade_data.port_num
    optional    integer    body    端口数
  --upgrade_data.service_bandwidth
    optional    integer    body    业务带宽
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD UpgradeInstanceSpec/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpgradeInstanceSpec/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "36e6d931-905d-434d-b808-670d35c5f270",
    "upgrade_data": {
      "basic_bandwidth": "string",
      "basic_qps": 3000,
      "bind_domain_num": 50,
      "elastic_bandwidth": "string",
      "elastic_service_bandwidth": 100,
      "elastic_service_bandwidth_type": 3,
      "port_num": 50,
      "service_bandwidth": 2
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD UpgradeInstanceSpec/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
