# ExecuteApprovalTasks

审批任务。
curl调用示例:
```
curl -i -H "Accept: application/json" -X PUT "https://accessip:port/rest/approval/v3.0/tasks/batch"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/approval/v3.0/tasks/batch`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --action
    required    string    body    审批操作，1~36个字符。
  --task_id.[N]
    required    array<string>    body    任务ID。
  --reason
    optional    string    body    审批意见。
  --target_users.[N].approval_user_id
    optional    string    body    审批节点的用户ID。最大长度36字符，由英文小写字母、数字、下划线、中划线组成。
  --target_users.[N].approval_user_name
    optional    string    body    审批节点的用户名称。首位为字母或_或@或。字符，其后字符为数字或字母或_或@或。字符。长度：5到32个字符。
  --target_users.[N].vdc_id
    optional    string    body    审批节点的用户对应的vdc的ID。最大长度36字符，由英文小写字母、数字、下划线、中划线组成。
  --target_users.[N].vdc_name
    optional    string    body    审批节点的用户对应的vdc的名称。长度在1-64之间，只能由英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --task_key
    optional    string    body    任务标识
  --variables.[N].key
    optional    string    body    审批字段名称
  --variables.[N].value
    optional    string    body    审批字段名称
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ExecuteApprovalTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ExecuteApprovalTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "reason": "value",
    "target_users": [
      {
        "approval_user_id": "value",
        "approval_user_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": [
      {}
    ],
    "task_key": "value",
    "variables": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ExecuteApprovalTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch_id": "1"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
