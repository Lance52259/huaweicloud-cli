# ShowServerConsoleOutput

获取弹性云服务器云主机的控制台日志。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}/console-output`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --length
    optional    integer    query    - 参数解释： 请求log行数。
    - 约束限制： 不涉及。
    - 取值范围： 大于等于-1。其中-1代表不限长度输出。
    - 默认取值： 不填时默认50。
```

## 请求示例

```bash
hcloud ECS ShowServerConsoleOutput --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  output
    string    云服务器控制台日志。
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
