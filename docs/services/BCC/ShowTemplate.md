# ShowTemplate

查询模板

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/templates/{{template_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --template_id
    required    string    path    模板ID
```

## 请求示例

```bash
hcloud BCC ShowTemplate --cli-profile=profileName --domain_id=value --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template.template_id
    string    模板ID
  template.template_name
    string    模板名称
  template.template_type
    string    模板类型枚举
  template.create_time
    string    模板创建时间
  template.last_update_time
    string    最后更新时间
  template.template_contents.[N]
    array<string>    模板项
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template": {
    "create_time": "string",
    "last_update_time": "string",
    "template_contents": [
      "task-details"
    ],
    "template_id": "string",
    "template_name": "string",
    "template_type": "system"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
