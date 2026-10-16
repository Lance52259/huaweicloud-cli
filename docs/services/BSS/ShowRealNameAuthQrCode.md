# ShowRealNameAuthQrCode

功能描述：客户在agent使用时获取人脸实名认证二维码地址，扫码完成实名认证

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/customers/real-name-auth-qrcode`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud BSS ShowRealNameAuthQrCode --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  qr_code_url
    string    人脸实名认证二维码地址。该二维码仅限单次使用，扫描后将自动失效。若未在10分钟内完成扫描，系统将自动作废。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qr_code_url": "https://xxx.com/qrcode/xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
