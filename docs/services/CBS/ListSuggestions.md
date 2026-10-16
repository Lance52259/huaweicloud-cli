# ListSuggestions

获取用户输入问题的提示问题列表。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/qabots/{{qabot_id}}/suggestions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --question
    required    string    body    用户输入的问题，长度为1~512。
  --top
    optional    integer    body    最多提示条数，默认为5，取值范围[1,10]。
```

## 请求示例

```bash
hcloud CBS ListSuggestions --cli-profile=profileName --project_id=value --qabot_id=value --question=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  questions.[N]
    array<string>    推荐问列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "questions": [
    "桌面云打不开",
    "桌面云无法登陆"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0022",
  "error_msg": "question can not be null"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
