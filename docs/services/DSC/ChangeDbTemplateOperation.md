# ChangeDbTemplateOperation

开启/停止脱敏任务

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/server/mask/dbs/templates/{{template_id}}/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    模板ID
  --status
    required    integer    body    脱敏任务状态
```

## 请求示例

```bash
hcloud DSC ChangeDbTemplateOperation --cli-profile=profileName --project_id=value --template_id=value --status=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    返回消息
  status
    string    返回状态，如'200','400'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
