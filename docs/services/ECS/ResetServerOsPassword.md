# ResetServerOsPassword

重置弹性云服务器管理帐号（root用户或Administrator用户）的密码。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/{{project_id}}/servers/{{server_id}}/os-reset-password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --reset-password.new_password
    required    string    body    弹性云服务器新密码。
    
    该接口不做密码安全性校验，设置的密码复杂度请遵循密码规则。密码规则：
    
    - 密码长度范围为8到26位。
    - 密码至少包含以下4种字符中的3种：
    - 大写字母
    - 小写字母
    - 数字
    - 特殊字符，包括!@$%^-_=+[{}]:,./?
    - 密码不能包含用户名或用户名的逆序。
    - Windows系统的弹性云服务器，不能包含用户名中超过两个连续字符的部分。
```

## 请求示例

```bash
hcloud ECS ResetServerOsPassword --cli-profile=profileName --project_id=value --server_id=value --reset-password.new_password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
