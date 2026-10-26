# StartCrsApprovalProcess

crs场景下启动审批流程

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/approval/v3.0/processes/start`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --callBackVerifyHostInfo
    required    string    query    ip地址和端口。
  --object_id
    required    string    body    审批对象ID。
  --object_type
    required    string    body    审批对象类型。
  --process_id
    required    string    body    审批流程ID。
  --approval_parameter_mode
    optional    string    body    审批参数模式
  --attachment_params
    optional    string    body    附加参数。
  --operate_type
    optional    string    body    操作类型。
  --service_access_config_id
    optional    string    body    两级云接入的ID
  --service_type
    optional    string    body    服务类型。
  --user_id
    optional    string    body    用户ID
  --user_name
    optional    string    body    用户name
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "attachment_params": "value",
    "object_id": "value",
    "object_type": "value",
    "operate_type": "value",
    "process_id": "value",
    "service_access_config_id": "value",
    "service_type": "value",
    "user_id": "value",
    "user_name": "value"
  },
  "query": {
    "callBackVerifyHostInfo": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
