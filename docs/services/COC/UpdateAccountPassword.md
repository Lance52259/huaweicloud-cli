# UpdateAccountPassword

回写改密结果。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/account-mgmt/accounts/password/update`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_type
    required    string    body    实例类型
  --password_change_result.[N].account_name
    required    string    body    改密账号名称
  --password_change_result.[N].detail
    required    string    body    改密结果详情
  --password_change_result.[N].plan_id
    required    string    body    改密计划唯一UUID
  --password_change_result.[N].resource_id
    required    string    body    改密资源id
  --password_change_result.[N].status_code
    required    string    body    改密结果状态码
  --resource_provider
    required    string    body    云服务
  --resource_type
    required    string    body    资源类型
  --vendor
    required    string    body    云服务厂商
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateAccountPassword --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateAccountPassword --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_type": "linux",
    "password_change_result": [
      {
        "account_name": "root",
        "detail": "{\"errCode\": \"DBS.200824\",\"externalMessage\": \"数据库帐号不存在\"}",
        "plan_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "resource_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "status_code": "200"
      }
    ],
    "resource_provider": "ecs",
    "resource_type": "cloudservers",
    "vendor": "HuaweiCloud"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateAccountPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data
    string    响应数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "success",
  "error_code": 0,
  "error_msg": "",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
