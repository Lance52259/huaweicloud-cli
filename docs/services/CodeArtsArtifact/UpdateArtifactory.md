# UpdateArtifactory

编辑非maven仓库信息

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`PUT /cloudartifact/v5/artifact/`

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
    docker|npm|go|pypi|rpm|composer|debian|conan|nuget|docker2|cocoapods|ohpm|generic。
    **默认取值**:
    无。
  --includes_pattern
    required    string    body    **参数解释**:
    路径包含规则。
    **约束限制**:
    最大长度512。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --repo_name
    required    string    body    **参数解释**:
    仓库名称。
    **约束限制**:
    长度1-20。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --repository_ids.[N]
    required    array<string>    body    **参数解释**:
    仓库id列表。仓库id，格式为{region}_{domainId}_{format}_{sequence}。可以从私有依赖库首页->仓库概览->仓库地址 url 中获取，最后两个"/"中间的字符串即为仓库id。
    **约束限制**:
    根据仓库id格式中region, domainId需要为有效值，format有效值为:npm|go|pypi|rpm|composer|maven|debian|conan|nuget|docker2|cocoapods|ohpm, sequence取值根据套餐不同有不同上限值。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --allow_anonymous
    optional    boolean    body    **参数解释**:
    是否允许匿名。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --auto_clean_snapshot
    optional    boolean    body    **参数解释**:
    自动清理快照。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
  --deployment_policy
    optional    string    body    **参数解释**:
    覆盖策略。
    **约束限制**:
    不涉及。
    **取值范围**:
    allowRedeploy：允许覆盖
    disableRedeploy：禁止覆盖
    readOnly：只读。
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
  --max_unique_snapshots
    optional    string    body    **参数解释**:
    最大不同快照个数。
    **约束限制**:
    不涉及。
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
  --snapshot_alive_days
    optional    string    body    **参数解释**:
    快照保存时间长度。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    无。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact UpdateArtifactory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact UpdateArtifactory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allow_anonymous": true,
    "auto_clean_snapshot": true,
    "deployment_policy": "string",
    "description": "string",
    "format": "string",
    "includes_pattern": "string",
    "max_unique_snapshots": "string",
    "project_id": "string",
    "repo_name": "string",
    "repository_ids": [
      {}
    ],
    "snapshot_alive_days": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact UpdateArtifactory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    结果状态
  trace_id
    string    请求id
  result
    object    请求返回结果，接口不同，返回不同
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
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
