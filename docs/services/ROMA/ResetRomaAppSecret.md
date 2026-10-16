# ResetRomaAppSecret

重置应用密钥

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/secret`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --instance_id
    required    string    path    实例ID
  --secret
    optional    string    body    应用认证访问SECRET,未提供（字段不存在或值为null）时随机生成
    - 字符集：英文字母、数字、！、@、#、$、%、+、=、点、中划线、斜线/
    - 复杂度：满足大小写字母、数字、特殊字符的复杂度组合，考虑兼容性暂时可不做
```

## 请求示例

```bash
hcloud ROMA ResetRomaAppSecret --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用ID
  secret
    string    应用认证访问SECRET,未提供（字段不存在或值为null）时随机生成
    - 字符集：英文字母、数字、！、@、#、$、%、+、=、点、中划线、斜线/
    - 复杂度：满足大小写字母、数字、特殊字符的复杂度组合，考虑兼容性暂时可不做
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "secret": "JNs1VK3vLdTT9Djd"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
