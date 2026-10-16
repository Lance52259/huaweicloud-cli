# ShowApprovalProcess

流程对接查询审批流程

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/approval/v3.0/adapter/process`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowApprovalProcess --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "processes": [
    {
      "id": "1902ee5f-c6b9-4958-b93f-179d8d373171",
      "level": 2,
      "process_name": "fwx_test0805",
      "remark": "",
      "steps": [
        {
          "step_id": 1,
          "step_users": [
            {
              "approval_user_id": "ca1403399e2a4e62833b7508d35f6408",
              "approval_user_name": "fwx_admin"
            },
            {
              "approval_user_id": "b3c3c44132b142b0bad18f074208c5c8",
              "approval_user_name": "sh_001"
            }
          ]
        },
        {
          "step_id": 2,
          "step_users": [
            {
              "approval_user_id": "dab7ffaaed3946ffa3d9d91c2032d494",
              "approval_user_name": "fwx_zh"
            }
          ]
        }
      ]
    },
    {
      "id": "4f1e0d51-fa9d-409c-aa61-294f6f7568da",
      "level": 1,
      "process_name": "zx_adm",
      "remark": "",
      "steps": [
        {
          "step_id": 1,
          "step_users": [
            {
              "approval_user_id": "0e2a94a3cabc4924b0432801787e8bb0",
              "approval_user_name": "zx_adm"
            }
          ]
        }
      ]
    },
    {
      "id": "5ac2ca59-7620-4f94-ab0b-2aae7bd3916b",
      "level": 0,
      "process_name": "test_adm",
      "remark": "",
      "steps": []
    }
  ],
  "total": "3"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
