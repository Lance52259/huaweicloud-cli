# AssociateScrumIssue

将一个工作项与一个或多个目标工作项建立关联关系,同时支持在同一次请求中取消已有关联。
关联关系建立后会同步生成 journal 动态记录,并受单工作项关联数量上限约束。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/issues/associate-issue`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --issueId
    required    integer    body    **参数解释**：
    源工作项ID。即需要建立关联关系的工作项唯一ID。
    **约束限制**：
    工作项必须存在且未被归档。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --projectUUId
    required    string    body    **参数解释**：
    源项目UUID。标识执行关联操作的源工作项所属项目。
    **约束限制**：
    32位UUID字符串,必填字段。
    **取值范围**：
    32个字符,由小写字母和数字组成。
    **默认取值**：
    不涉及。
  --associatedIssueIdList.[N]
    optional    array<string>    body    **参数解释**：
    待关联工作项ID列表。本次操作需要新增关联关系的目标工作项ID集合。
    **约束限制**：
    每个元素为字符串形式的工作项ID(服务端自动转换为整数);不能包含issueId自身;单工作项关联总数受系统上限约束。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attachProjectUUId
    optional    string    body    **参数解释**：
    目标项目UUID。标识待关联工作项所属的项目;跨项目关联时必填,同项目关联时可省略。
    **约束限制**：
    32位UUID字符串;若与projectUUId不同则视为跨项目关联。
    **取值范围**：
    32个字符,由小写字母和数字组成。
    **默认取值**：
    不涉及。
  --unassociatedIssueIdList.[N]
    optional    array<string>    body    **参数解释**：
    待取消关联工作项ID列表。本次操作需要解除关联关系的目标工作项ID集合;可在同一次请求中混合使用以支持关联关系调整。
    **约束限制**：
    每个元素为字符串形式的工作项ID;仅处理已存在的关联关系。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan AssociateScrumIssue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan AssociateScrumIssue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associatedIssueIdList": [
      {}
    ],
    "attachProjectUUId": "45fba8eff9f3492585ce846767028f73",
    "issueId": 71058791,
    "projectUUId": "45fba8eff9f3492585ce846767028f73",
    "unassociatedIssueIdList": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan AssociateScrumIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].subject
    string    工作项标题
  result.[N].issue_id
    integer    工作项ID
  result.[N].project.project_name
    string    项目名称
  result.[N].project.project_id
    string    项目id
  result.[N].user.user_num_id
    integer    用户数字id
  result.[N].user.user_id
    string    用户uuid
  result.[N].user.user_name
    string    账号名
  result.[N].user.nick_name
    string    用户昵称
  result.[N].status.id
    string    状态id
  result.[N].status.name
    string    状态id对应的值
  status
    string    **参数解释**：
    接口整体响应状态。
    **取值范围**：
    - success：关联工作项成功。
    - error：关联工作项失败,详见错误码说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "associateIssueId": 71058792,
      "associateProjectId": 13628638,
      "associateType": "associate",
      "authorId": 1274137,
      "createdOn": "2026-09-01 20:37:39",
      "flag": true,
      "identifier": "27bdd22a0eeb4eefa431bebd2940b082",
      "issueId": 71058791,
      "projectId": 13628638,
      "region": "cn-north-4"
    }
  ],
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
