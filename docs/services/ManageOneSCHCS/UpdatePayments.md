# UpdatePayments

运营管理员提交充值信息，充值金额可为正值或者负值。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/metering/v3.0/prepayment/payments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --accountId
    required    string    body    账户ID
  --accountName
    required    string    body    账户名称
  --value
    required    string    body    充值金额，取值范围为-999999999.999999到999999999.999999
  --description
    optional    string    body    描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdatePayments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdatePayments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accountId": "value",
    "accountName": "value",
    "description": "value",
    "value": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdatePayments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
