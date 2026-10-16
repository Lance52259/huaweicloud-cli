# ListSubscriptions

分页返回请求者的所有的订阅列表，订阅列表按照订阅创建时间进行升序排列。分页查询可以指定offset以及limit。如果订阅者不存在，返回空列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint
    optional    string    query    订阅终端。
  --fuzzy_remark
    optional    string    query    检索的订阅备注字段，模糊匹配。最大长度限制为128个字节。
  --limit
    optional    integer    query    查询数量限制。
    
    取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --offset
    optional    integer    query    偏移量。
    
    偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --protocol
    optional    string    query    协议名称， 枚举值：http、https、sms、email、functionstage。
  --status
    optional    integer    query    状态。
    0：未确认
    1：已确认
    2：不需要确认
    3：已取消确认
    4：已经删除。
```

## 请求示例

1. 执行 `hcloud SMN ListSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN ListSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint": "value",
    "fuzzy_remark": "value",
    "limit": 1,
    "offset": 1,
    "protocol": "value",
    "status": 1
  }
}
```

```bash
hcloud SMN ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  subscription_count
    integer    订阅者个数。
  subscriptions.[N].topic_urn
    string    Topic的唯一的资源标识。
  subscriptions.[N].protocol
    string    不同协议对应不同的endpoint（接受消息的接入点）。目前支持的协议包括：
    
    "default": 默认协议。
    
    “email”：邮件传输协议，endpoint为邮箱地址。
    
    “sms”：短信传输协议，endpoint为手机号码。
    
    “functionstage”：FunctionGraph（函数）传输协议，endpoint为一个函数。
    
    “http”、“https”：HTTP/HTTPS传输协议，endpoint为URL。
  subscriptions.[N].subscription_urn
    string    订阅者的唯一资源标识。
  subscriptions.[N].owner
    string    Topic创建者的项目ID。
  subscriptions.[N].endpoint
    string    接受消息的接入点。
  subscriptions.[N].remark
    string    备注。
  subscriptions.[N].status
    integer    订阅者状态：0表示订阅还未确认，1表示已经确认，3表示已经取消确认。
  subscriptions.[N].filter_polices.[N].name
    string    过滤策略名称。
    包含小写英文字母([a-z])、数字([0-9])、下划线(\_)，下划线不得开始、结尾或连续出现，长度限制{1,32}，不能是smn_开头。
  subscriptions.[N].filter_polices.[N].string_equals.[N]
    array<string>    字符串精确匹配数组。数组长度[1, 10]，数组内容不能重复，值不能为null或者空字符串“ ”，长度限制[1,32]，中英文、数字、下划线
  subscriptions.[N].extension.verification_code_enabled
    boolean    是否启用验证码发送确认短信，默认为false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "subscription_count": 2,
  "subscriptions": [
    {
      "endpoint": "xxxxxxxxxxx",
      "filter_polices": [
        {
          "name": "alarm",
          "string_equals": [
            "os",
            "process"
          ]
        },
        {
          "name": "service",
          "string_equals": [
            "api",
            "db"
          ]
        }
      ],
      "owner": "762bdb3251034f268af0e395c53ea09b",
      "protocol": "sms",
      "remark": "",
      "status": 0,
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837",
      "topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1"
    },
    {
      "endpoint": "xx@example.com",
      "filter_polices": [
        {
          "name": "alarm",
          "string_equals": [
            "os",
            "process"
          ]
        },
        {
          "name": "service",
          "string_equals": [
            "api",
            "db"
          ]
        }
      ],
      "owner": "762bdb3251034f268af0e395c53ea09b",
      "protocol": "email",
      "remark": "",
      "status": 0,
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:a2d52a9f5c3b47f48c3fafb177a58796",
      "topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
