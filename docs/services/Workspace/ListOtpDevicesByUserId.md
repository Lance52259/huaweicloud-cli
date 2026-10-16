# ListOtpDevicesByUserId

该接口用于查询相应用户下面的OTP设备。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/users/{{user_id}}/otp-devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户ID。
```

## 请求示例

```bash
hcloud Workspace ListOtpDevicesByUserId --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  otp_devices.[N].id
    string    用户otp 信息id。
  otp_devices.[N].user_id
    string    用户id。
  otp_devices.[N].user_name
    string    用户名。
  otp_devices.[N].status
    string    用户otp设备状态
    UNREGISTER: 未绑定
    REGISTERED：已绑定
  otp_devices.[N].create_time
    string    用户otp设备绑定时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "otp_devices": [
    {
      "create_time": "2020-04-10 06:45:14",
      "id": "5311a768c22f4d30914fe50ffdfd1ba5",
      "status": "UNREGISTER",
      "user_id": "8a2c3f9579d240820179d51e6caf0001",
      "user_name": "zhangsan"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
