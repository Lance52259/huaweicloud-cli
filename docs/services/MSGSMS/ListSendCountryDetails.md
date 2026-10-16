# ListSendCountryDetails

该接口用于用户查询短信发送的国家信息

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/country`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --country_name_en
    optional    string    query    国家(英文)
  --country_name_zh
    optional    string    query    国家(中文)
```

## 请求示例

```bash
hcloud MSGSMS ListSendCountryDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].country_id
    integer    国家id
  [N].country_name_en
    string    国家(英文)
  [N].country_name_zh
    string    国家(中文)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "country_id": 93,
    "country_name_en": "Afghanistan",
    "country_name_zh": "阿富汗"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
