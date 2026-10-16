# ShowMemberGroupAndStream

只能由管理员或者委托管理员调用，获取组织成员日志组日志流

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/lts/{{member_account_id}}/all-streams`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --member_account_id
    required    string    path    成员账号ID
```

## 请求示例

```bash
hcloud LTS ShowMemberGroupAndStream --cli-profile=profileName --project_id=value --member_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results
    array    -
  results.log_group_id
    string    -
  results.log_group_name
    string    -
  results.log_streams
    array    -
  results.log_streams.log_stream_id
    string    -
  results.log_streams.log_stream_name
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "log_group_id": "dc4367b1-687e-42e3-81be-a0f882aa35bf",
      "log_group_name": "lts-group-kw2p",
      "log_streams": [
        {
          "log_stream_id": "bbc3e4e5-c289-42c6-a373-18a2dd95adbe",
          "log_stream_name": "lts-topic-lcbz"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
