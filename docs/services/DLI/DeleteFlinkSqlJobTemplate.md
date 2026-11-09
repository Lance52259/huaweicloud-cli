# DeleteFlinkSqlJobTemplate

删除一个Flink作业模板，即使当前模板正在被作业使用，也允许删除。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    模板ID。
```

## 请求示例

```bash
hcloud DLI DeleteFlinkSqlJobTemplate --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    响应正确与否的标志，true表示成功。
  message
    string    消息内容。
  template.template_id
    integer    模板ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "删除模板成功",
  "template": {
    "template_id": 2
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.18005",
  "error_msg": "模板不存在请指定已存在的模板ID"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
