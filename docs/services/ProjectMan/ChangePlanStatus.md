# ChangePlanStatus

更新发布/迭代状态

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/planservice/projects/{{project_id}}/plans/{{plan_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    发布/迭代唯一ID
  --operate
    required    string    body    **参数解释**：
    操作类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - start：开始发布/迭代计划
    - complete：完成发布/迭代计划
    - reset：将计划状态设置为"未开始"
    - restart：重新开始发布/迭代计划
    - move：将工作项移动到其他迭代
    **默认取值**：
    不涉及。
  --move_to_sprint_id
    optional    string    body    **参数解释**：
    将工作项移动到指定迭代ID。operate参数值为complete时，需要将未完成的工作项移动到其他迭代。
    **约束限制**：
    operate参数值为complete时需填写。空字符串表示将工作项移动到"待规划"。
    **取值范围**：
    长度为18~19个字符的数字字符串。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud ProjectMan ChangePlanStatus --cli-profile=profileName --project_id=value --plan_id=value --operate=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    返回状态。
    **取值范围**：
    - success：操作成功
    - error：操作失败
  message
    string    **参数解释**：
    提示信息。
    **取值范围**：
    不涉及。
  result.cannot_finish_ar.[N].id
    string    **参数解释**：
    工作项唯一ID。
    **取值范围**：
    不涉及。
  result.cannot_finish_ar.[N].title
    string    **参数解释**：
    工作项标题。
    **取值范围**：
    不涉及。
  result.cannot_finish_ar.[N].number
    string    **参数解释**：
    工作项编号。
    **取值范围**：
    不涉及。
  result.cannot_finish_ar.[N].category
    string    **参数解释**：
    工作项分类。
    **取值范围**：
    不涉及。
  result.cannot_finish_ar.[N].status.name
    string    **参数解释**：
    状态名称。
    **取值范围**：
    不涉及
  result.cannot_finish_ar.[N].status.belonging
    string    **参数解释**：
    工作项的状态属性。
    **取值范围**：
    START、IN_PROGRESS、END。
  result.cannot_finish_ar.[N].assignee.user_id
    string    用户ID。
  result.cannot_finish_ar.[N].assignee.user_num_id
    integer    用户短ID。
  result.cannot_finish_ar.[N].assignee.user_name
    string    用户名称。
  result.cannot_finish_ar.[N].assignee.domain_id
    string    用户所属域ID。
  result.cannot_finish_ar.[N].assignee.domain_name
    string    租户名称。
  result.cannot_finish_ar.[N].assignee.nick_name
    string    用户昵称。
  result.cannot_finish_ar.[N].assignee.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.cannot_finish_ar.[N].assignee.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.cannot_finish_ar.[N].assignee.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.cannot_finish_ar.[N].baseline
    string    **参数解释**：
    工作项基线状态。
    **取值范围**：
    - baselined：已基线
    - unbaseline：未基线
    - ""：未基线
  result.cannot_finish_ar.[N].change_status
    string    **参数解释**：
    工作项变更状态。
    **取值范围**：
    - cannot_finish：不可完成
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "string",
  "result": {
    "cannot_finish_ar": [
      {
        "assignee": {
          "domain_id": "4e919d73499648e3b0292cd3cbef806a",
          "domain_name": "devcloud_devcloud_01",
          "nick_name": "测试账号",
          "role_code": "Product manager,Project manager",
          "role_id": "8dc2cd191a104148a77f937681f9a5d6,6af50476ba89492698d237fb6fa456d6",
          "role_name": "项目管理员,项目经理",
          "user_id": "a360371833bf4c558f796fd707b44daf",
          "user_name": "devcloud_devcloud_01",
          "user_num_id": 4091
        },
        "baseline": "string",
        "category": "string",
        "change_status": "string",
        "id": "string",
        "number": "string",
        "status": {
          "belonging": "IN_PROGRESS",
          "name": "string"
        },
        "title": "string"
      }
    ]
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
