# BatchDeleteTrashes

批量删除回收站

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`DELETE /cloudartifact/v5/trashes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "format": "string",
    "id": "string",
    "include_pattern": "string",
    "status": "string",
    "uri": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
