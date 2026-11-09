# CancelScrumAssociate

取消两个工作项之间的关联关系。仅项目创建者、项目管理员、工作项责任人、创建人或具有编辑权限的角色可执行取消操作。
取消后会同步生成 journal 动态记录。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/issues/cancel-associate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --attachIssueId
    required    integer    body    **参数解释**：
    待取消关联的目标工作项ID。
    **约束限制**：
    必须与源工作项已存在关联关系;不存在则返回错误码DEV_21_400806。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --issueId
    required    integer    body    **参数解释**：
    源工作项ID。即需要解除关联关系的工作项唯一ID。
    **约束限制**：
    工作项必须存在且未被归档。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --projectUUId
    required    string    body    **参数解释**：
    源项目UUID。标识执行取消关联操作的源工作项所属项目。
    **约束限制**：
    32位UUID字符串,必填字段。
    **取值范围**：
    32个字符,由小写字母和数字组成。
    **默认取值**：
    不涉及。
  --attachProjectUUId
    optional    string    body    **参数解释**：
    目标项目UUID。标识被取消关联工作项所属的项目;跨项目取消时必填。
    **约束限制**：
    32位UUID字符串。
    **取值范围**：
    32个字符,由小写字母和数字组成。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CancelScrumAssociate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CancelScrumAssociate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachIssueId": 71058792,
    "attachProjectUUId": "45fba8eff9f3492585ce846767028f73",
    "issueId": 71058791,
    "projectUUId": "45fba8eff9f3492585ce846767028f73"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CancelScrumAssociate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.identifier
    string    **参数解释**：
    关联关系唯一标识。
    **取值范围**：
    32个字符,由小写字母和数字组成。
  result.issueId
    integer    **参数解释**：
    源工作项ID。
    **取值范围**：
    不涉及。
  result.projectId
    integer    **参数解释**：
    源项目数字ID。
    **取值范围**：
    不涉及。
  result.associateType
    string    **参数解释**：
    关联类型。
    **取值范围**：
    - associate：关联工作项。
  result.associateIssueId
    integer    **参数解释**：
    被关联工作项ID。
    **取值范围**：
    不涉及。
  result.associateProjectId
    integer    **参数解释**：
    被关联项目数字ID。
    **取值范围**：
    不涉及。
  result.createdOn
    string    **参数解释**：
    关联关系创建时间。
    **取值范围**：
    格式为yyyy-MM-dd HH:mm:ss。
  result.authorId
    integer    **参数解释**：
    创建该关联关系的用户ID。
    **取值范围**：
    不涉及。
  result.flag
    boolean    **参数解释**：
    关联关系有效标识。
    **取值范围**：
    - true：关联有效。
    - false：关联已失效。
  status
    string    **参数解释**：
    接口整体响应状态。
    **取值范围**：
    - success：取消关联工作项成功。
    - error：取消关联工作项失败,详见错误码说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "associateIssueId": 71058792,
    "associateProjectId": 13628638,
    "associateType": "associate",
    "authorId": 1274137,
    "createdOn": "2026-09-01 20:37:39",
    "flag": true,
    "identifier": "27bdd22a0eeb4eefa431bebd2940b082",
    "issueId": 71058791,
    "projectId": 13628638
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "DEV_21_400806",
    "reason": "工作项关联关系不存在"
  },
  "status": "error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
