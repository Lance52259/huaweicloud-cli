# SignSpecialAgreement

签署特殊云服务声明,目前可签署自动支付协议。开启自动支付协议之后,调用下单接口时，华为云将进行自动扣费。若因账户余额不足导致扣费失败，系统会生成待支付订单，您可前往费用中心-我的订单查看，届时您需手动完成支付。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/tenants/special-agreements/signed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --agreement_type
    required    string    body    当前服务协议类型:
    AUTO_PAY: 自动支付协议
  --to_sign
    required    boolean    body    是否为去签署,true:签署;false:取消签署
```

## 请求示例

1. 执行 `hcloud MetaStudio SignSpecialAgreement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio SignSpecialAgreement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agreement_type": "value",
    "to_sign": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio SignSpecialAgreement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agreement_type
    string    当前服务协议类型
  current_version
    string    当前服务协议版本
  signed_version
    string    签署服务协议版本
  signed_time
    string    协议签署时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_version": "V20230512",
  "signed_time": "202-05-20T08:43:17Z",
  "signed_version": "V20230512"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
