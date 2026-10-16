# ResetAdministrator

首次调用时新建DDM管理员帐号并设置密码。后续调用时仅更新管理员密码。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/admin-user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --name
    required    string    body    管理员账号用户名。
    - 长度为1-32个字符。
    - 必须以字母开头。
    - 可以包含字母，数字、下划线，不能包含其它特殊字符。
  --password
    required    string    body    管理员账号密码。
    - 长度为8~32位。
    - 必须是大写字母（A~Z）、小写字母（a~z）、数字（0~9）、特殊字符~!@#%^*-_=+?的组合。
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
```

## 请求示例

```bash
hcloud DDM ResetAdministrator --cli-profile=profileName --project_id=value --instance_id=value --name=value --password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
