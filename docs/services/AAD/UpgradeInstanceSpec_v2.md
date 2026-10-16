# UpgradeInstanceSpec

修改实例规格

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`PUT /v2/aad/instance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud AAD UpgradeInstanceSpec/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpgradeInstanceSpec/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_id": "value",
    "upgrade_data": {
      "basic_bandwidth": "value",
      "basic_qps": 1,
      "bind_domain_num": 1,
      "elastic_bandwidth": "value",
      "elastic_service_bandwidth": 1,
      "elastic_service_bandwidth_type": 1,
      "port_num": 1,
      "service_bandwidth": 1
    }
  }
}
```

```bash
hcloud AAD UpgradeInstanceSpec/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
