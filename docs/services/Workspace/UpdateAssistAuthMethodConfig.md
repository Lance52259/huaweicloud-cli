# UpdateAssistAuthMethodConfig

更新辅助认证策略配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/assist-auth-config/method-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    optional    string    body    认证类型。
    OTP：OTP辅助认证
    RADIUS: RADIUS认证
  --otp_config_info.app_id
    optional    string    body    认证服务接入账号。
  --otp_config_info.app_secret
    optional    string    body    认证服务接入密码。
  --otp_config_info.apply_objects.[N].object_id
    optional    string    body    用户/用户组id。
  --otp_config_info.apply_objects.[N].object_name
    optional    string    body    用户/用户组名称。
  --otp_config_info.apply_objects.[N].object_type
    optional    string    body    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
  --otp_config_info.apply_rule.rule
    optional    string    body    认证应用对象。
    - INTERNET：互联网接入，rule_type为ACCESS_MODE时可选该值
    - PRIVATE：专线接入，rule_type为ACCESS_MODE时可选该值
  --otp_config_info.apply_rule.rule_type
    optional    string    body    认证应用对象类型。
    - ACCESS_MODE：接入类型
  --otp_config_info.auth_server_access_mode
    optional    string    body    辅助认证服务接入模式
    INTERNET：互联网接入
    DEDICATED：专线接入
    SYSTEM_DEFAULT：系统默认
  --otp_config_info.auth_url
    optional    string    body    辅助认证服务器地址。
  --otp_config_info.cert_content
    optional    string    body    pem格式证书内容。
  --otp_config_info.enable
    optional    boolean    body    是否启用。
  --otp_config_info.id
    optional    string    body    认证id。
  --otp_config_info.receive_mode
    optional    string    body    验证码接收模式
    VMFA：虚拟MFA设备
    HMFA：硬件MFA设备
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateAssistAuthMethodConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "OTP",
    "otp_config_info": {
      "app_id": "string",
      "app_secret": "string",
      "apply_objects": [
        {
          "object_id": "string",
          "object_name": "string",
          "object_type": "USER"
        }
      ],
      "apply_rule": {
        "rule": "string",
        "rule_type": "string"
      },
      "auth_server_access_mode": "INTERNET",
      "auth_url": "string",
      "cert_content": "string",
      "enable": true,
      "id": "string",
      "receive_mode": "VMFA"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
