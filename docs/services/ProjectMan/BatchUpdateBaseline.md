# BatchUpdateBaseline

批量基线或取消基线

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/planservice/projects/{{project_id}}/plans/batch-baseline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ids.[N]
    required    array<string>    body    **参数解释**：
    发布/迭代计划ID列表，通过[发布/迭代计划列表查询](ListPlan.xml)接口获取，响应消息体中的**id**字段的值就是发布/迭代ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --attribute.baseline
    optional    string    body    **参数解释**：
    基线或取消基线操作类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - baselined：基线发布/迭代计划
    - unbaseline：取消基线，恢复发布/迭代计划
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud ProjectMan BatchUpdateBaseline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchUpdateBaseline --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attribute": {
      "baseline": "value"
    },
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan BatchUpdateBaseline --cli-profile=profileName --cli-jsonInput=request.json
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
    - success：批量操作成功
    - error：批量操作失败
  message
    string    **参数解释**：
    返回消息。
    **取值范围**：
    不涉及。
  result.success_num
    number    **参数解释**：
    批量操作成功的数量。
    **取值范围**：
    不涉及。
  result.fail_num
    number    **参数解释**：
    批量操作失败的数量。
    **取值范围**：
    不涉及。
  result.success.[N].id
    string    **参数解释**：
    发布/迭代计划ID。
    **取值范围**：
    长度为18~19个字符的数字字符串。
  result.success.[N].modified_by
    string    **参数解释**：
    最近更新人ID。
    **取值范围**：
    不涉及。
  result.failed.[N].id
    string    **参数解释**：
    发布/迭代计划ID。
    **取值范围**：
    长度为18~19个字符的数字字符串。
  result.failed.[N].modified_by
    string    **参数解释**：
    最近更新人ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "fail_num": 0,
    "failed": [
      {
        "id": 956200745322848257,
        "modified_by": "a360371833bf4c558f796fd707b44daf"
      }
    ],
    "success": [
      {
        "id": 956200745322848257,
        "modified_by": "a360371833bf4c558f796fd707b44daf"
      }
    ],
    "success_num": 0
  },
  "status": "success"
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
