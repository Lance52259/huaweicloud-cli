# CollectKeyWords

用户问关键词统计。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/qabots/{{qabot_id}}/requests/keywords`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --end_time
    optional    string    query    查询的结束时间，long，UTC时间，默认值为当前时间的毫秒数。
  --start_time
    optional    string    query    查询的起始时间，long，UTC时间，默认值为0。
  --top
    optional    integer    query    关键词最多显示的个数，默认值为10，取值范围0-50。
```

## 请求示例

1. 执行 `hcloud CBS CollectKeyWords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS CollectKeyWords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value",
    "top": 1
  }
}
```

```bash
hcloud CBS CollectKeyWords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keywords.[N].keyword
    string    关键词。
  keywords.[N].freq
    integer    关键词频次。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keywords": [
    {
      "freq": 15,
      "keyword": "桌面云"
    },
    {
      "freq": 15,
      "keyword": "弹性云服务器"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0021",
  "error_msg": "request parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
