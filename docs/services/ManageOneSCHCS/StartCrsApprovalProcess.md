# StartCrsApprovalProcess

crs场景下启动审批流程

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/approval/v3.0/processes/start`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS StartCrsApprovalProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
