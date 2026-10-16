# ChangeOrder

订单更新，调用该接口更新包周期产品订单信息，返回待支付订单信息。
> 该接口目前属于公测阶段，部分region暂时无法使用


- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/orders/change`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CBR ChangeOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ChangeOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_service_console_url": "value",
    "is_auto_pay": true,
    "product_info": {
      "product_id": "value",
      "resource_size": 1,
      "resource_size_measure_id": 1,
      "resource_spec_code": "value"
    },
    "promotion_info": "value",
    "resource_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR ChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
