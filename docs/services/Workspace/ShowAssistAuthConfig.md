# ShowAssistAuthConfig

查询辅助认证的配置信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/assist-auth-config/method-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --main_auth_config_id
    optional    string    query    主认证配置id
```

## 请求示例

```bash
hcloud Workspace ShowAssistAuthConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  otp_config_info.id
    string    认证id。
  otp_config_info.enable
    boolean    是否启用。
  otp_config_info.receive_mode
    string    验证码接收模式
    VMFA：虚拟MFA设备
    HMFA：硬件MFA设备
  otp_config_info.auth_url
    string    辅助认证服务器地址。
  otp_config_info.app_id
    string    认证服务接入账号。
  otp_config_info.app_secret
    string    认证服务接入密码。
  otp_config_info.auth_server_access_mode
    string    辅助认证服务接入模式
    INTERNET：互联网接入
    DEDICATED：专线接入
    SYSTEM_DEFAULT：系统默认
  otp_config_info.cert_content
    string    pem格式证书内容。
  otp_config_info.apply_rule.rule_type
    string    认证应用对象类型。
    - ACCESS_MODE：接入类型
  otp_config_info.apply_rule.rule
    string    认证应用对象。
    - INTERNET：互联网接入，rule_type为ACCESS_MODE时可选该值
    - PRIVATE：专线接入，rule_type为ACCESS_MODE时可选该值
  otp_config_info.apply_objects.[N].object_type
    string    绑定对象类型枚举。
    - USER：用户
    - USER_GROUP：用户组
    - ALL: 全部用户
  otp_config_info.apply_objects.[N].object_id
    string    用户/用户组id。
  otp_config_info.apply_objects.[N].object_name
    string    用户/用户组名称。
  main_auth_config_id
    string    主认证配置id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "otp_config_info": {
    "enable": true,
    "receive_mode": "VMFA"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
