# UpdateNotification

云审计服务支持修改已创建关键操作通知配置项，通过notification_id的字段匹配修改对象，notification_id必须已经存在。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/notifications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --notification_id
    required    string    body    关键操作通知id。
  --notification_name
    required    string    body    标识关键操作名称。
  --operation_type
    required    string    body    标识操作类型。
    目前支持的操作类型有完整类型(complete)和自定义类型(customized)。
    完整类型下，CTS发送通知的对象为已对接服务的所有事件。
    自定义类型下，CTS发送通知的对象是在operations列表中指定的事件。
  --status
    required    string    body    标识关键操作通知状态，包括正常(enabled)，停止(disabled)两种状态。
  --agency_name
    optional    string    body    云服务委托名称。
    参数值为"cts_admin_trust"时，修改追踪器会自动创建一个云服务委托：cts_admin_trust。
  --filter.condition
    optional    string    body    多条件关系。
    - AND 表示所有过滤条件满足后生效。
    - OR 表示有任意一个条件满足时生效。
  --filter.is_support_filter
    optional    boolean    body    是否打开高级筛选开关。
  --filter.rule.[N]
    optional    array<string>    body    高级过滤条件规则，示例如下："key != value"，格式为：字段 规则 值。
    -字段取值范围：api_version,code,trace_rating,trace_type,resource_id,resource_name。
    -规则：!= 或 =。
    - 值：api_version正则约束：^(a-zA-Z0-9_-.){1,64}$；code：最小长度1，最大长度256；trace_rating枚举值："normal", "warning", "incident"；trace_type枚举值："ConsoleAction", "ApiCall", "SystemAction"；resource_id：最小长度1，最大长度350；resource_name：最小长度1，最大长度256
  --notify_user_list.[N].user_group
    optional    string    body    IAM用户组。
  --notify_user_list.[N].user_list.[N]
    optional    array<string>    body    IAM用户。
  --operations.[N].resource_type
    optional    string    body    标识资源类型。
  --operations.[N].service_type
    optional    string    body    标识云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
    已对接的云服务列表参见《云审计服务用户指南》“支持的服务”章节。
  --operations.[N].trace_names.[N]
    optional    array<string>    body    标识事件名称。
  --topic_id
    optional    string    body    消息通知服务的topic_urn或者函数工作流的func_urn，当“status”字段为enabled时，该字段必填。
    - 消息通知服务的topic_urn可以通过消息通知服务的查询主题列表API获取，示例：urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2。
    - 函数工作流的func_urn可以通过函数工作流的获取函数列表API获取，示例：urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test。
```

## 请求示例

1. 执行 `hcloud CTS UpdateNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CTS UpdateNotification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "filter": {
      "condition": "value",
      "is_support_filter": true,
      "rule": [
        {}
      ]
    },
    "notification_id": "value",
    "notification_name": "value",
    "notify_user_list": [
      {
        "user_group": "value",
        "user_list": [
          {}
        ]
      }
    ],
    "operation_type": "value",
    "operations": [
      {
        "resource_type": "value",
        "service_type": "value",
        "trace_names": [
          {}
        ]
      }
    ],
    "status": "value",
    "topic_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CTS UpdateNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notification_name
    string    标识关键操作名称。
  operation_type
    string    标识操作类型。
    目前支持的操作类型有完整类型(complete)和自定义类型(customized)。
    完整类型下，CTS发送通知的对象为已对接服务的所有事件。
    自定义类型下，CTS发送通知的对象是在operations列表中指定的事件。
  agency_name
    string    云服务委托名称。
  operations.[N].service_type
    string    标识云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
    已对接的云服务列表参见《云审计服务用户指南》“支持的服务”章节。
  operations.[N].resource_type
    string    标识资源类型。
  operations.[N].trace_names.[N]
    array<string>    标识事件名称。
  notify_user_list.[N].user_group
    string    IAM用户组。
  notify_user_list.[N].user_list.[N]
    array<string>    IAM用户。
  status
    string    标识关键操作通知状态，包括正常(enabled)，停止(disabled)两种状态。
  topic_id
    string    消息通知服务的topic_urn或者函数工作流的func_urn。
    - 消息通知服务的topic_urn可以通过消息通知服务的查询主题列表API获取，示例：urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2。
    - 函数工作流的func_urn可以通过函数工作流的获取函数列表API获取，示例：urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test。
  notification_id
    string    关键操作通知的唯一标识。
  notification_type
    string    关键操作通知类型，根据topic_id区分为消息通知服务(smn)和函数工作流(fun)。
  project_id
    string    项目ID。
  create_time
    integer    关键操作通知创建时间戳。
  filter.condition
    string    多条件关系。
    - AND 表示所有过滤条件满足后生效。
    - OR 表示有任意一个条件满足时生效。
  filter.is_support_filter
    boolean    是否打开高级筛选开关。
  filter.rule.[N]
    array<string>    高级过滤条件规则，示例如下："key != value"，格式为：字段 规则 值。
    -字段取值范围：api_version,code,trace_rating,trace_type,resource_id,resource_name。
    -规则：!= 或 =。
    - 值：api_version正则约束：^(a-zA-Z0-9_-.){1,64}$；code：最小长度1，最大长度256；trace_rating枚举值："normal", "warning", "incident"；trace_type枚举值："ConsoleAction", "ApiCall", "SystemAction"；resource_id：最小长度1，最大长度350；resource_name：最小长度1，最大长度256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1634001495876,
  "notification_id": "6d4a09bb-aa8e-40db-9e87-0d5e203823a8",
  "notification_name": "keyOperate_info_cfwy",
  "notification_type": "smn",
  "notify_user_list": [
    {
      "user_group": "admin",
      "user_list": [
        "test",
        "test1"
      ]
    },
    {
      "user_group": "CTS view",
      "user_list": [
        "test2",
        "test3"
      ]
    }
  ],
  "operation_type": "customized",
  "operations": [
    {
      "resource_type": "tracker",
      "service_type": "CTS",
      "trace_names": [
        "createTracker",
        "deleteTraceker"
      ]
    },
    {
      "resource_type": "notification",
      "service_type": "CTS",
      "trace_names": [
        "deleteNotification",
        "updateNotification"
      ]
    },
    {
      "resource_type": "pe",
      "service_type": "AOM",
      "trace_names": [
        "deletePolicyGroup",
        "updatePolicyGroup",
        "createPolicyGroup"
      ]
    }
  ],
  "project_id": "24edf66e79d04187acb99a463e610764",
  "status": "enabled",
  "topic_id": "urn:smn:{regionid}:24edf66e79d04187acb99a463e610764:foo"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
