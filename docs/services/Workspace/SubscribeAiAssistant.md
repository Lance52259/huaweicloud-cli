# SubscribeAiAssistant

订阅用户可以使用ai提供的能力。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/users/ai-assistant/subscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --add.project.project_id
    optional    string    body    项目ID
  --add.usergroups.[N].group_id
    optional    string    body    用户组ID。
  --add.users.[N].user_id
    optional    string    body    用户id。
  --delete.project.project_id
    optional    string    body    项目ID
  --delete.usergroups.[N].group_id
    optional    string    body    用户组ID。
  --delete.users.[N].user_id
    optional    string    body    用户id。
```

## 请求示例

1. 执行 `hcloud Workspace SubscribeAiAssistant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace SubscribeAiAssistant --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add": {
      "project": {
        "project_id": "value"
      },
      "usergroups": [
        {
          "group_id": "value"
        }
      ],
      "users": [
        {
          "user_id": "value"
        }
      ]
    },
    "delete": {
      "project": {
        "project_id": "value"
      },
      "usergroups": [
        {
          "group_id": "value"
        }
      ],
      "users": [
        {
          "user_id": "value"
        }
      ]
    }
  }
}
```

```bash
hcloud Workspace SubscribeAiAssistant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
