# CreateSession

问答会话API由开启会话、处理会话、关闭会话三个接口组成。用户可通过调用该接口创建会话。该接口仅支持老用户，新用户请优先使用问答机器人API接口进行调用。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/qabots/{{qabot_id}}/sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    机器人标识符。
```

## 请求示例

```bash
hcloud CBS CreateSession --cli-profile=profileName --project_id=value --qabot_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_id
    string    会话标识符。
  greeting
    string    机器人问候语。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "greeting": "HI，我是您配置的机器人，现在可以跟我说话啦。",
  "session_id": "6604d8170cd84440a81281e5a3a04f5c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0022",
  "error_msg": "请求参数内容错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
