# UpdateOrder

更新订单，要求token只能是MapDS的op_svc token。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`PUT /v1/map/orders/{{order_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MapDS UpdateOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS UpdateOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "download_obs_link": "obs://bucketname/key/dir/",
    "provider": 1,
    "status": 1
  },
  "path": {
    "order_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MapDS UpdateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
