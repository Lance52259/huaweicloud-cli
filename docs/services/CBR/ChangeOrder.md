# ChangeOrder

订单更新，调用该接口更新包周期产品订单信息，返回待支付订单信息。
> 该接口目前属于公测阶段，部分region暂时无法使用


- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/orders/change`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --product_info.product_id
    required    string    body    产品标识，通过订购询价接口获得，长度限制：1-64，只能由字母、数字、“_”、“-”组成。
  --product_info.resource_size
    required    integer    body    资源容量大小，取值范围：10-10485760
  --product_info.resource_spec_code
    required    string    body    **参数解释：**
    用户购买云服务产品的资源规格。
    **约束限制：**
    不涉及
    **取值范围：**
    vault.backup.server.normal：云服务器存储库，
    vault.backup.turbo.normal：弹性文件系统存储库,
    vault.backup.database.normal：数据库存储库，
    vault.backup.volume.normal：云硬盘存储库，
    vault.backup.rds.normal：RDS存储库，
    vault.replication.server.normal：云服务器复制存储库，
    vault.hybrid.server.normal：云服务器混合云存储库
    **默认取值：**
    不涉及
  --resource_id
    required    string    body    待变更的资源ID
  --cloud_service_console_url
    optional    string    body    云服务ConsoleURL。订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息
  --is_auto_pay
    optional    boolean    body    是否自动支付，默认非自动支付：false
  --product_info.resource_size_measure_id
    optional    integer    body    资源容量度量标识，枚举值17：GB
  --promotion_info
    optional    string    body    购买折扣
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR ChangeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ChangeOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_service_console_url": "string",
    "is_auto_pay": true,
    "product_info": {
      "product_id": "string",
      "resource_size": 0,
      "resource_size_measure_id": 0,
      "resource_spec_code": "vault.backup.server.normal"
    },
    "promotion_info": "string",
    "resource_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR ChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  orderId
    string    订单ID
  retCode
    number    变更状态码
  retMsg
    string    变更信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "CS2305291628MSG5A",
  "retCode": 0,
  "retMsg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
