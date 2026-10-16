# BatchCreateSubscriptionsFilterPolices

创建订阅者的消息过滤策略。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --polices.[N].filter_polices.[N].name
    required    string    body    过滤策略名称。
    包含小写英文字母([a-z])、数字([0-9])、下划线(\_)，下划线不得开始、结尾或连续出现，长度限制{1,32}，不能是smn_开头。
  --polices.[N].filter_polices.[N].string_equals.[N]
    required    array<string>    body    字符串精确匹配数组。数组长度[1, 10]，数组内容不能重复，值不能为null或者空字符串“ ”，长度限制[1,32]，中英文、数字、下划线
  --polices.[N].subscription_urn
    required    string    body    订阅者的唯一的资源标识，可通过[查询订阅者列表](ListSubscriptions.xml)获取该标识。
```

## 请求示例

1. 执行 `hcloud SMN BatchCreateSubscriptionsFilterPolices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN BatchCreateSubscriptionsFilterPolices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "polices": [
      {
        "filter_polices": [
          {
            "name": "value",
            "string_equals": [
              {}
            ]
          }
        ],
        "subscription_urn": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SMN BatchCreateSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  batch_result.[N].code
    string    执行结果code
  batch_result.[N].message
    string    执行结果message
  batch_result.[N].subscription_urn
    string    订阅者urn
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch_result": [
    {
      "code": "SMN.00011027",
      "message": "Parameter: subscription_urn is invalid.",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:90b22be1efab4cd6924703c5b228e59f"
    },
    {
      "code": "SMN.00011027",
      "message": "Parameter: subscription_urn is invalid.",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:c872b769e60d45f682f1da44eb4dbee3"
    }
  ],
  "request_id": "be368401641b406d8c28a79915ba3589"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
