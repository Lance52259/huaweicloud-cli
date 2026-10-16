# CollectHotQuestions

获取完全匹配的热点标准问题列表。
默认按照完全匹配标准问题被问及的频次降序排序。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/qabots/{{qabot_id}}/qa-pairs/hots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --domain
    optional    string    query    热点问题所属的领域。如果指定领域为非空字符串则从指定领域中查询热点问题，否则从所有标准问题中查询热点问题。
  --domain_id
    optional    string    query    统计的目标问题类别id。
  --end_time
    optional    string    query    查询的结束时间，long，UTC时间，默认值为当前时间的毫秒数。
  --exclude
    optional    boolean    query    true:根据问答对信息展示热点问题（如：热点问题对应的问答对“你好”发生了修改，变成了 “你好啊”，此时热点问题也将返回 “你好啊”；但是如果这个问题对被删除，则“你好”不会被展示在热点问中）
    false: 不根据问答对信息展示热点问题。
  --start_time
    optional    string    query    查询的起始时间，long，UTC时间，默认值为0。
  --top
    optional    integer    query    热点问题最多显示的个数，默认值为10，取值范围1-20。
```

## 请求示例

1. 执行 `hcloud CBS CollectHotQuestions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS CollectHotQuestions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  },
  "query": {
    "domain": "value",
    "domain_id": "value",
    "end_time": "value",
    "exclude": true,
    "start_time": "value",
    "top": 1
  }
}
```

```bash
hcloud CBS CollectHotQuestions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  questions.[N].qa_pair_id
    string    问答对ID。
  questions.[N].st_question
    string    标准问题。
  questions.[N].domain
    string    标准问题所属领域。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "questions": [
    {
      "domain": "桌面云",
      "qa_pair_id": "****",
      "st_question": "桌面云打不开"
    },
    {
      "domain": "桌面云",
      "qa_pair_id": "****",
      "st_question": "桌面云无法登录"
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
