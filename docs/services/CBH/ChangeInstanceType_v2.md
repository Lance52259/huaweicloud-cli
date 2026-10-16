# ChangeInstanceType

修改单机堡垒机实例类型。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cbs/instance/type`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    query    实例id
  --availability_zone
    optional    string    query    可用分区名称。
    
    可参考接口"获取服务可用区"获取
  --is_auto_pay
    optional    integer    query    是否自动支付，下单订购后，是否自动从客户的华为云账户中支付，而不需要客户手动去进行支付。
    - 1：是（会自动选择折扣和优惠券进行优惠，然后自动从客户华为云账户中支付），自动支付失败后会生成订单成功(该订单应付金额是优惠后金额)、但订单状态为“待支付”，等待客户手动支付(手动支付时，客户还可以修改系统自动选择的折扣和优惠券)
    - 0：否（需要客户手动去支付，客户可以选择折扣和优惠券。）
    
    默认值为“0”
```

## 请求示例

```bash
hcloud CBH ChangeInstanceType/v2 --cli-profile=profileName --project_id=value --server_id=value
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
