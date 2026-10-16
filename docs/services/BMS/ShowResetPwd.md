# ShowResetPwd

查询是否支持一键重置密码

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/{{server_id}}/os-resetpwd-flag`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID。可以从裸金属服务器控制台查询，或者通过调用7.3.4-查询裸金属服务器列表（OpenStack原生）API获取。
```

## 请求示例

```bash
hcloud BMS ShowResetPwd --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resetpwd_flag
    string    是否支持重置密码。True：支持一键重置密码。False：不支持一键重置密码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resetpwd_flag": "False"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
