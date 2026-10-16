# ListVoices

查询已注册的声音列表。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vcs/voices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    查询已注册的声音列表，每页查询显示的条目数量，默认：10
  --offset
    required    string    query    查询已注册的声音列表，页码偏移量，表示从此页码偏移量开始查询，offset大于等于0， 默认：0
```

## 请求示例

```bash
hcloud SIS ListVoices --cli-profile=profileName --project_id=value --limit=1 --offset=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体流程，调用失败无此字段。
    
    在某些错误情况下可能没有此令牌字符串。
  result.voices.[N].voice_name
    string    注册成功的声音名称。
  result.voices.[N].language
    string    注册成功的声音语种。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "voices": [
      {
        "language": "chinese",
        "voice_name": "chinese_xiaoming_001"
      },
      {
        "language": "chinese",
        "voice_name": "chinese_xiaoming_002"
      }
    ]
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SIS.0101",
  "error_msg": "auth failed, please check if token correct"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
