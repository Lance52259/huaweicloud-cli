# ValidateAuthorization

鉴权能否使用当前工作空间资源接口用于验证用户是否有权限访问和使用当前工作空间中的资源。该接口适用于以下场景：当用户尝试访问或操作工作空间中的资源时，系统需要确认用户是否具有相应的权限。使用该接口的前提条件是用户已登录且工作空间已存在。鉴权成功后，用户可以正常访问和使用工作空间资源；若鉴权失败，接口将返回相应的错误信息，如用户无权限或工作空间不存在等。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/auth`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**：工作空间ID。获取方法请参见[[查询工作空间列表](ListWorkspace.xml)](tag:hc,hk)。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
  --requests.[N].action
    required    string    body    **参数解释**：细粒度action。
    **取值范围**不涉及。
  --requests.[N].action_id
    required    string    body    **参数解释**：随机UUID，用来定位使用。
    **取值范围**不涉及。
  --requests.[N].resource
    optional    string    body    **参数解释**：资源。
    **取值范围**不涉及。
  --requests.[N].service_attributes.{*}
    optional    string    body    **参数解释**：操作对象。
    **取值范围**不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ValidateAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ValidateAuthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "requests": [
      {
        "action": "value",
        "action_id": "value",
        "resource": "value",
        "service_attributes": {
          "{*}": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ValidateAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].action
    string    **参数解释**：细粒度权限。
    **取值范围**：不涉及。
  results.[N].verdict
    string    **参数解释**：鉴权通过与否。
    **取值范围**：
    - allow：通过。
    - deny：不通过。
  results.[N].action_id
    string    **参数解释**：随机的uuid，用来定位问题使用。
    **取值范围**：不涉及。
  results.[N].resource
    string    **参数解释**：请求资源。
    **取值范围**：不涉及。
  results.[N].cause.[N].policy_name
    string    **参数解释**：策略名称。
    **取值范围**：不涉及。
  results.[N].cause.[N].condition.[N].key
    string    **参数解释**：操作属性。
    **取值范围**：不涉及。
  results.[N].cause.[N].condition.[N].operator
    string    **参数解释**：操作符号。
    **取值范围**：不涉及。
  results.[N].cause.[N].condition.[N].value.[N]
    array<string>    **参数解释**：操作符的值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "action": "modelarts:trainJob:get",
      "action_id": "cf6ad5b9_bd73_4354_b663_364348597e29",
      "verdict": "allow"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
