# BatchDeleteTrashes

批量删除回收站

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`DELETE /cloudartifact/v5/trashes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N].format
    optional    string    body    仓库类型
  --[N].id
    optional    string    body    仓库id
  --[N].include_pattern
    optional    string    body    路径白名单
  --[N].status
    optional    string    body    状态
  --[N].uri
    optional    string    body    URI
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "format": "value",
    "id": "value",
    "include_pattern": "value",
    "status": "value",
    "uri": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.successNum
    integer    **参数解释**：
    成功数目。
    **取值范围**：
    不涉及。
  result.failedNum
    integer    **参数解释**：
    失败数目。
    **取值范围**：
    不涉及。
  result.failedMessages.[N]
    array<string>    **参数解释**：
    失败原因。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "failedMessages": [
      "string"
    ],
    "failedNum": 0,
    "successNum": 0
  },
  "status": "success",
  "trace_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
