# UpdatePhoneName

根据phoneId修改phoneName。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cloud-phone/phones/{{phone_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --phone_id
    required    string    path    云手机id。
  --phone_name
    required    string    body    云手机名称，必须为小写字母（a-z）、大写字母（A-Z）、数字（0-9）、中文字符、中划线-、下划线_，且不得超过60个字符。
```

## 请求示例

```bash
hcloud CPH UpdatePhoneName --cli-profile=profileName --project_id=value --phone_id=value --phone_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "135d898e69344a13925a0899e1a4ac53"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
