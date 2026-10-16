# ListRetentionHistories

获取镜像老化记录

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --filter
    optional    string    query    应填写 limit::{limit}|offset::{offset}, 其中{limit}为返回条数,{offset}为起始索引, 注意：offset和limit参数需要配套使用
  --limit
    optional    string    query    返回条数。注意：offset和limit参数需要配套使用。
  --offset
    optional    string    query    起始索引。注意：offset和limit参数需要配套使用。
```

## 请求示例

1. 执行 `hcloud SWR ListRetentionHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListRetentionHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace": "value",
    "repository": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud SWR ListRetentionHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  retention_log.[N].created_at
    string    创建时间
  retention_log.[N].id
    integer    ID
  retention_log.[N].namespace
    string    组织名
  retention_log.[N].repo
    string    镜像仓库名
  retention_log.[N].retention_id
    integer    老化规则ID
  retention_log.[N].rule_type
    string    规则
  retention_log.[N].tag
    string    镜像版本
  total
    integer    总个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "retention_log": [
    {
      "created_at": "2020-04-17T08:01:09.658309Z",
      "id": 9088,
      "namespace": "hwstaff_l00283074",
      "repo": "experience_2048",
      "retention_id": 91,
      "rule_type": "{\"template\":\"tag_rule\",\"params\":{\"num\":\"7\"},\"tag_selectors\":[]}",
      "tag": "4"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
