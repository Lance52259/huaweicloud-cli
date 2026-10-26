# ActionDeployment

操作应用部署（执行、停止）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/deployments-action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --action_type
    required    string    body    操作类型。取值范围：execute-执行，stop-停止。
  --ids.[N]
    required    array<string>    body    部署ID列表，最多支持10个ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ActionDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ActionDeployment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_type": "value",
    "ids": [
      {}
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ActionDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "deploy_id": "23baa00b-bade-4473-b147-d73a6cfcc1a7",
      "history_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
