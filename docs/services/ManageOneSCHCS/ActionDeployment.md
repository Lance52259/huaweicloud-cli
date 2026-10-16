# ActionDeployment

操作应用部署（执行、停止）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/deployments-action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS ActionDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ActionDeployment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS ActionDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
