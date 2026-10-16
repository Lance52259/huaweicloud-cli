# UpdateAssistAuthMethodConfig

更新辅助认证策略配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/assist-auth-config/method-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Workspace UpdateAssistAuthMethodConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_type": "value",
    "otp_config_info": {
      "app_id": "value",
      "app_secret": "value",
      "apply_objects": [
        {
          "object_id": "value",
          "object_name": "value",
          "object_type": "value"
        }
      ],
      "apply_rule": {
        "rule": "value",
        "rule_type": "value"
      },
      "auth_server_access_mode": "value",
      "auth_url": "value",
      "cert_content": "value",
      "enable": true,
      "id": "value",
      "receive_mode": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAssistAuthMethodConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
