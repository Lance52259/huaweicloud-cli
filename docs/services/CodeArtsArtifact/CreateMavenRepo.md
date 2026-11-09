# CreateMavenRepo

创建maven仓库

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`POST /cloudartifact/v5/maven/repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --format
    required    string    body    **参数解释**:
    制品类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    maven2。
    **默认取值**:
    无。
  --repository_name
    required    string    body    **参数解释**:
    仓库名称。
    **约束限制**:
    长度1-50。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --type
    required    string    body    **参数解释**:
    仓库类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    hosted：本地仓库。
    **默认取值**:
    无。
  --description
    optional    string    body    **参数解释**:
    仓库描述。
    **约束限制**:
    最大长度200。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --includes_pattern
    optional    string    body    **参数解释**:
    路径包含规则。
    **约束限制**:
    最大长度512。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --project_id
    optional    string    body    **参数解释**:
    项目ID，可以从调用API处获取，也可以从控制台获取。获取方式请参考[获取项目ID](CloudArtifact_api_0015.xml)。
    **约束限制**:
    只能由英文字母、数字组成，且长度为32个字符。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --release
    optional    string    body    **参数解释**:
    release仓库名称。
    **约束限制**:
    长度1-50。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --share_right
    optional    string    body    **参数解释**:
    共享权限级别。
    **约束限制**:
    不涉及。
    **取值范围**:
    PROJECT。
    **默认取值**:
    无。
  --snapshot
    optional    string    body    **参数解释**:
    snapshot仓库名称。
    **约束限制**:
    长度1-50。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact CreateMavenRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact CreateMavenRepo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "仓库描述",
    "format": "maven2",
    "includes_pattern": "**/*",
    "project_id": "035a1e9da3074adfb57acd1da494d736",
    "release": "example",
    "repository_name": "example",
    "share_right": "PROJECT",
    "snapshot": "example",
    "type": "hosted"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact CreateMavenRepo --cli-profile=profileName --cli-jsonInput=request.json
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
  result.release
    string    **参数解释**：
    release仓库ID。
    **取值范围**：
    不涉及。
  result.snapshot
    string    **参数解释**：
    snapshot仓库ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "release": "string",
    "snapshot": "string"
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
