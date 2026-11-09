# BatchCreateSubscriptionsFilterPolices

创建订阅者的消息过滤策略。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SMN BatchCreateSubscriptionsFilterPolices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN BatchCreateSubscriptionsFilterPolices --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "polices": [
      {
        "filter_polices": [
          {
            "name": "string",
            "string_equals": [
              {}
            ]
          }
        ],
        "subscription_urn": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN BatchCreateSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
