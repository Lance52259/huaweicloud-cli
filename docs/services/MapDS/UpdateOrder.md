# UpdateOrder

更新订单，要求token只能是MapDS的op_svc token。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`PUT /v1/map/orders/{{order_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --order_id
    required    string    path    CBC订单ID
  --status
    required    integer    body    1：处理中，
    
    2：已完成，
    
    3：失败
  --download_obs_link
    optional    string    body    文件下载的obs链接
  --provider
    optional    integer    body    供应商名单
    枚举值：
    1.长光/ChangGuang
    2.四维/SiWei
    3.国测/GuoCe
    4.华为/Huawei
```

## 请求示例

1. 执行 `hcloud MapDS UpdateOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS UpdateOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "download_obs_link": "value",
    "provider": 1,
    "status": 1
  },
  "path": {
    "order_id": "value"
  }
}
```

```bash
hcloud MapDS UpdateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
