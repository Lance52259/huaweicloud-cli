# NovaShowServerConsoleLogs

显示弹性云服务器控制台日志。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST 14 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --os-getConsoleOutput.length
    required    integer    body    请求log行数。取值范围大于等于-1，其中-1代表不限长度输出。
```

## 请求示例

```bash
hcloud ECS NovaShowServerConsoleLogs --cli-profile=profileName --project_id=value --server_id=value --os-getConsoleOutput.length=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  output
    string    控制台输出为字符串。控制字符将被转义以创建有效的JSON字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "output": "FAKE CONSOLEOUTPUT\nANOTHER\nLAST LINE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
