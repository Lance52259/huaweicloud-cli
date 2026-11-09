# ShowGroupNoteRequiredAttributes

获取代码组检视意见必填项

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/setting/note-required-attributes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowGroupNoteRequiredAttributes/v4 --cli-profile=profileName --group_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].note_required_attributes.[N].name
    string    **参数解释：**
    必填字段名称。
    描述：Body
    严重程度：Severity
    指派给：AssigneeId
    意见分类：ReviewCategories
    意见模块：ReviewModules
  [N].note_required_attributes.[N].is_required
    boolean    **参数解释：**
    是否必填。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "note_required_attributes": [
    {
      "is_required": true,
      "name": "AssigneeId"
    },
    {
      "is_required": true,
      "name": "Body"
    },
    {
      "is_required": true,
      "name": "ReviewCategories"
    },
    {
      "is_required": true,
      "name": "ReviewModules"
    },
    {
      "is_required": true,
      "name": "Severity"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
