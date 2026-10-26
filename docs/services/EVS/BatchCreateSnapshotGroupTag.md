# BatchCreateSnapshotGroupTag

为指定快照组添加标签。标准快照当前只在部分区域支持，具体的区域列表请通过控制台查询详情。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/snapshot-groups/{{snapshot_group_id}}/tags/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_group_id
    required    string    path    **参数解释**
    快照组ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --tags.[N].key
    required    string    body    **参数解释**
    标签键。
    **约束限制**
    同一资源的key值不能重复。
    最大长度36个字符。
    **取值范围**
    字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    **默认取值**
    不涉及。
  --tags.[N].value
    required    string    body    **参数解释**
    标签值。
    **约束限制**
    最大长度43个字符。
    **取值范围**
    字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud EVS BatchCreateSnapshotGroupTag --cli-profile=profileName --project_id=value --snapshot_group_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "EVS.XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
