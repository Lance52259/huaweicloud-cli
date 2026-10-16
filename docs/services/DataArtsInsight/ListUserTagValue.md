# ListUserTagValue

获取用户标签值

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tags/value`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    用户类型，支持用户类型：user, userGroup
  --limit
    optional    integer    query    返回条目数，默认值10
  --offset
    optional    integer    query    返回条目的起始offset，默认值0
```

## 请求示例

```bash
hcloud DataArtsInsight ListUserTagValue --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据总量
  page_data.[N].user_id
    string    用户Id
  page_data.[N].account_name
    string    用户名
  page_data.[N].type
    string    用户类型，user，userGroup
  page_data.[N].tag_values.{*}.[N]
    array<string>    用户标签值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "page_data": [
    {
      "account_name": "string",
      "tag_values": {
        "{*}": [
          "string"
        ]
      },
      "type": "string",
      "user_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
