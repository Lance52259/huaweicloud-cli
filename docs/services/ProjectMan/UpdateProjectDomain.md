# UpdateProjectDomain

更新项目的领域

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{project_id}}/domains/{{domain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    领域id
  --domain_name
    required    string    body    领域名称
```

## 请求示例

```bash
hcloud ProjectMan UpdateProjectDomain --cli-profile=profileName --project_id=value --domain_id=value --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_name
    string    领域名称
  domain_id
    string    领域id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "123cefde62004de2b62b5e8dd2c2b3af",
  "domain_name": "领域demo"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
