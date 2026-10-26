# ShowOrderList

获取全部订单列表，支持分页查询，支持对名称模糊查询。
MapDS的运维账号op_svc登录，列举全部用户订单。普通用户登录只能列举自己的订单。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`GET /v1/map/orders`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    一次返回列表的最大条目数 ，默认值为10。limit大于0且不大于10。
  --offset
    optional    integer    query    分页列表的起始页，默认值为0。
    offset大于等于0。
  --sku_name
    optional    string    query    Sku名称，支持模糊查询
  --status
    optional    integer    query    任务状态
    订单状态，枚举
    -1: 列举全部状态
    0：已付款，
    1：处理中，
    2：已完成，
    3：失败
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MapDS ShowOrderList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MapDS ShowOrderList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "sku_name": "value",
    "status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MapDS ShowOrderList --cli-profile=profileName --cli-jsonInput=request.json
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
