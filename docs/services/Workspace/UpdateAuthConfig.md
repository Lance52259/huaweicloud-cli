# UpdateAuthConfig

增量更新指定认证配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/auth-configs/{{auth_config_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_config_id
    required    string    path    认证配置ID
  --login_captcha.enabled
    optional    boolean    body    是否开启滑块验证码。
  --login_captcha.trigger_threshold
    optional    integer    body    用户登录失败 trigger_threshold 次后开始要求验证码认证。验证码不启用时无意义，启用时若不传默认为 3。
  --sms_login_enabled
    optional    boolean    body    是否开启短信登录。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateAuthConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateAuthConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "login_captcha": {
      "enabled": true,
      "trigger_threshold": 0
    },
    "sms_login_enabled": true
  },
  "path": {
    "auth_config_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateAuthConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auth_config_id
    string    认证配置ID。
  sms_login_enabled
    boolean    是否开启短信登录。
  login_captcha.enabled
    boolean    是否开启滑块验证码。
  login_captcha.trigger_threshold
    integer    用户登录失败 trigger_threshold 次后开始要求验证码认证。验证码不启用时无意义，启用时若不传默认为 3。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_config_id": 1234567890,
  "sms_login_enabled": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
