# ShowRuleDetail

获取一条规则的详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/routemgr/rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --rule_id
    required    string    path    规则ID
```

## 请求示例

```bash
hcloud IEF ShowRuleDetail --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule.created_at
    string    创建时间
  rule.description
    string    规则描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  rule.fail_messages
    integer    转发失败的消息数
  rule.id
    string    规则ID
  rule.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  rule.in_using
    boolean    是否启用规则，默认为true（启用）
  rule.name
    string    规则名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的规则名唯一
  rule.project_id
    string    项目ID
  rule.source.created_at
    string    创建时间
  rule.source.description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  rule.source.id
    string    端点ID
  rule.source.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  rule.source.is_shared
    boolean    是否共享
  rule.source.name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  rule.source.project_id
    string    项目ID
  rule.source.properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  rule.source.type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  rule.source.updated_at
    string    更新时间
  rule.source_resource.{*}
    string    源端点资源。示例：
    - rest: {"path":"\<standard uri format\>"}
    - eventbus: {"topic":"\<project id\>/nodes/\<node id\>/user/\<租户自定义且满足eventbus topic要求的字符串\>","node_id":"\<node id\>"}
  rule.target.created_at
    string    创建时间
  rule.target.description
    string    端点描述，最大长度255，不允许^~#$%&*<>()[]{}'"\
  rule.target.id
    string    端点ID
  rule.target.ief_instance_id
    string    [铂金版实例ID，如果为空则表示是专业版实例。](tag:hws,hws_hk)[铂金版实例ID](tag:hcs,hcs_sm)
  rule.target.is_shared
    boolean    是否共享
  rule.target.name
    string    端点名称，只允许中文字符、英文字符、数字、下划线、中划线，最大长度64
    同一个账号中创建的端点名唯一
  rule.target.project_id
    string    项目ID
  rule.target.properties.{*}
    object    端点的属性，端点需要对外展示的属性，示例：
    - dis:
    {"domain_id":"user's domain id"}
    - servicebus:
    {"service_port":8080}
    - apigw:
    {"domain_id":"user's domain id"}
  rule.target.type
    string    端点类型。枚举值：
    - dis
    - servicebus
    - apigw
  rule.target.updated_at
    string    更新时间
  rule.target_resource.{*}
    string    目的端点资源，示例：
    - dis: {"channel": "dis channel name"}
    - servicebus: {"path": "/request path"}
    - apigw: {"resource": "http://ssss.com"}
    - eventbus: {"topic": "/xxxx"}
  rule.updated_at
    string    更新时间
  rule.success_messages
    integer    转发成功的消息数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule": {
    "created_at": "2022-06-07T03:09:03Z",
    "description": "",
    "fail_messages": 0,
    "id": "18bcb8bb-019b-4a5b-835b-6a444b3b04e9",
    "ief_instance_id": "",
    "in_using": true,
    "name": "eventbus-to-dis",
    "project_id": "ed202955e111444e8ced21a1bd75fc59",
    "source": {
      "created_at": "2019-03-09T11:42:45Z",
      "description": "",
      "id": "6bf2fda9-810c-40ed-8623-ff9396fe357d",
      "ief_instance_id": "",
      "is_shared": true,
      "name": "SystemEventBus",
      "project_id": "9ff38382ccc546ac9635800c3315a5e2",
      "properties": {},
      "type": "eventbus",
      "updated_at": "2021-10-11T09:16:09Z"
    },
    "source_resource": {
      "node_id": "5a98f0d8-6827-45e8-871d-b865111fbe68",
      "topic": "ed202955e111444e8ced21a1bd75fc59/nodes/5a98f0d8-6827-45e8-871d-b865111fbe68/user/aaa"
    },
    "success_messages": 0,
    "target": {
      "created_at": "2022-06-07T03:06:03Z",
      "description": "",
      "id": "da14393a-b65a-4303-b74d-4cdf1dc44784",
      "ief_instance_id": "",
      "is_shared": false,
      "name": "test",
      "project_id": "ed202955e111444e8ced21a1bd75fc59",
      "properties": {
        "domain_id": "d0857ebddc514a7381c3673363e61337"
      },
      "type": "dis",
      "updated_at": "2022-06-07T03:06:03Z"
    },
    "target_resource": {
      "channel": "dis-I5QG"
    },
    "updated_at": "2022-06-07T03:09:03Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
