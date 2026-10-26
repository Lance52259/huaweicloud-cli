# StartApprovalTask

审批任务。
curl调用示例:
```
curl -i -H "Accept: application/json" -X PUT "https://accessip:port/rest/approval/v3.0/tasks"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/approval/v3.0/tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --comments
    optional    string    body    审批意见。1~1024个字符。
  --result
    optional    string    body    审批操作结果。1~36个字符。
  --step_users.[N].approval_user_id
    optional    string    body    审批节点的用户ID。最大长度36字符，由英文小写字母、数字、下划线、中划线组成。
  --step_users.[N].approval_user_name
    optional    string    body    审批节点的用户名称。首位为字母或_或@或。字符，其后字符为数字或字母或_或@或。字符。长度：5到32个字符。
  --step_users.[N].vdc_id
    optional    string    body    审批节点的用户对应的vdc的ID。最大长度36字符，由英文小写字母、数字、下划线、中划线组成。
  --step_users.[N].vdc_name
    optional    string    body    审批节点的用户对应的vdc的名称。长度在1-64之间，只能由英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --task_id.[N]
    optional    array<string>    body    任务ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS StartApprovalTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS StartApprovalTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "comments": "value",
    "result": "value",
    "step_users": [
      {
        "approval_user_id": "value",
        "approval_user_name": "value",
        "vdc_id": "value",
        "vdc_name": "value"
      }
    ],
    "task_id": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS StartApprovalTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
