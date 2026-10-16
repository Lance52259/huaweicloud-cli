# CopyConfiguration

复制参数模板。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/{{config_id}}/copy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    被复制的参数模板ID。
  --name
    required    string    body    复制后的参数模板模板名称
    参数模板名称在1到64个字符之间，区分大小写，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。
  --description
    optional    string    body    参数模板描述。
    默认为空。取值范围：长度不超过256位，且不能包含回车和>!<"&'=特殊字符。
```

## 请求示例

```bash
hcloud DDS CopyConfiguration --cli-profile=profileName --project_id=value --config_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration_id
    string    复制后的参数模板ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration": {
    "configuration_id": "7b4e07852bd54016906e89461b3182cdpr02"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
