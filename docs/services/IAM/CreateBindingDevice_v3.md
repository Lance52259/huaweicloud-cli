# CreateBindingDevice

该接口可以用于绑定MFA设备。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-MFA/mfa-devices/bind`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IAM CreateBindingDevice/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateBindingDevice/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "authentication_code_first": "value",
    "authentication_code_second": "value",
    "serial_number": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IAM CreateBindingDevice/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
