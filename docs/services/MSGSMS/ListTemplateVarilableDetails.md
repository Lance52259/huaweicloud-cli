# ListTemplateVarilableDetails

该接口用于用户查询模板参数。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/templates/{{id}}/varilable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    模板ID
```

## 请求示例

```bash
hcloud MSGSMS ListTemplateVarilableDetails --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    integer    变量id
  results.[N].user_name
    string    用户名
  results.[N].temp_name
    string    模板名称
  results.[N].variable_index
    integer    变量索引
  results.[N].variable_type
    string    变量类型
  results.[N].variable_length
    integer    变量长度
  results.[N].variable_desc
    string    变量描述
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    "string"
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
