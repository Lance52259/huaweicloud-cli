# CreateBindingDevice

该接口可以用于绑定MFA设备。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-MFA/mfa-devices/bind`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --authentication_code_first
    required    string    body    第一组验证码。
  --authentication_code_second
    required    string    body    第二组验证码。
  --serial_number
    required    string    body    MFA设备序列号。
  --user_id
    required    string    body    待绑定MFA设备的IAM用户ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM CreateBindingDevice/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateBindingDevice/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authentication_code_first": "string",
    "authentication_code_second": "string",
    "serial_number": "string",
    "user_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM CreateBindingDevice/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 409）

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
