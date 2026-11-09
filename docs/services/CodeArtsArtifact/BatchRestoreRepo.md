# BatchRestoreRepo

批量还原回收站

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`PUT /cloudartifact/v5/trashes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].format
    optional    string    body    **参数解释**:
    制品类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    maven2|docker|npm|go|pypi|rpm|composer|debian|conan|nuget|docker2|cocoapods|ohpm|generic。
    **默认取值**:
    无。
  --[N].id
    optional    string    body    **参数解释**:
    仓库id，格式为{region}_{domainId}_{format}_{sequence}。可以从私有依赖库首页->仓库概览->仓库地址 url 中获取，最后两个"/"中间的字符串即为仓库id。
    **约束限制**:
    根据仓库id格式中region, domainId需要为有效值，format有效值为:npm|go|pypi|rpm|composer|maven|debian|conan|nuget|docker2|cocoapods|ohpm, sequence取值根据套餐不同有不同上限值。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --[N].status
    optional    string    body    **参数解释**:
    当前仓库状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    active：正常。
    trash：废弃。
    delete：删除。
    **默认取值**:
    无。
  --[N].uri
    optional    string    body    **参数解释**:
    待还原的仓库路径。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact BatchRestoreRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact BatchRestoreRepo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "format": "rpm",
    "id": "xx-xxxxx-x_5a775fdcb14f4431b6c0015618140bc3_rpm_2",
    "status": "active",
    "uri": "xx-xxxxx-x_5a775fdcb14f4431b6c0015618140bc3_rpm_2/1/2"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact BatchRestoreRepo --cli-profile=profileName --cli-jsonInput=request.json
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
