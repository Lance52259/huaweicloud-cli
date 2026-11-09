# CreateComputes

添加计算资源

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/computes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --charge_mode
    required    string    body    计费模式，postPaid=按需计费，prePaid=包周期计费。
  --spec_code
    required    string    body    资源规格，从规格列表查询获取。
  --stride_num
    required    integer    body    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  --type
    required    string    body    资源类型，包括RAY资源，取值范围RAY，默认值RAY
  --charge_info
    optional    string    body    计费信息，购买包周期产品时，也就是charge_mode为prePaid时不能为空。
  --charge_info.is_auto_pay
    optional    boolean    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。true：为自动支付。false：为手动支付，默认该方式。
  --charge_info.is_auto_renew
    optional    boolean    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，表示是否自动续订，续订时会自动支付。 按月订购时续订周期默认为1个月，按年订购时续订周期默认为1年，续订周期可自定义修改。true：为自动续订。false：为不自动续订，默认该方式。
  --charge_info.period_num
    optional    integer    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，指定订购的时间。取值范围：当period_type为month时，取值为1~9。当period_type为year时，取值为1~3。当传入浮点型时，会自动截取为整型。
  --charge_info.period_type
    optional    string    body    购买包周期产品时，也就是charge_mode为prePaid时生效，为必选值，订购周期类型。取值范围：MONTH：包月；YEAR：包年。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric CreateComputes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateComputes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charge_info": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "MONTH"
    },
    "charge_mode": "postPaid",
    "spec_code": "string",
    "stride_num": 0,
    "type": "RAY"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric CreateComputes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    资源ID
  spec_code
    string    资源规格，从规格列表查询获取。
  stride_num
    integer    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  charge_mode
    string    计费模式，postPaid=按需计费，prePaid=包周期计费。
  type
    string    资源类型，包括RAY资源，取值范围RAY，默认值RAY
  status
    string    资源状态，包括PREPARING、RELEASING、RUNNING、SCALEIN、SCALEOUT、FREEZING、DELETED、DELETING
  order_id
    string    订单号，计费模式为包周期时有值
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "charge_mode": "postPaid",
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "order_id": "string",
  "spec_code": "string",
  "status": "PREPARING",
  "stride_num": 0,
  "type": "RAY"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
