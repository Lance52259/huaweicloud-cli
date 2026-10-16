# ResizeInstance

变更云堡垒机实例。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cbs/instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    body    云堡垒机实例ID，使用UUID格式表示。
  --attach_disk_size
    optional    integer    body    附加磁盘大小。单位TB
    
    > 说明：
    附加磁盘和规格自带磁盘大小不能超过300TB。
  --is_auto_pay
    optional    integer    body    是否自动支付，下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。
    - 1：是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)
    - 0：否（需要客户手动去支付，客户可以选择折扣和优惠券。）
    
    默认值为“0”
  --new_resource_spec_code
    optional    string    body    待变更云堡垒机规格ID，例如：
    - cbh.basic.50
    - cbh.enhance.50
    
    可参考接口"查询云堡垒机规格信息"获取
```

## 请求示例

1. 执行 `hcloud CBH ResizeInstance/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH ResizeInstance/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attach_disk_size": 1,
    "is_auto_pay": 1,
    "new_resource_spec_code": "value",
    "server_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH ResizeInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS22xxx82xx5AssGxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
