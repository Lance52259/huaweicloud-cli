# ListNotifications

查询创建的关键操作通知规则。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/notifications/{{notification_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --notification_type
    required    string    path    通知类型。
  --notification_name
    optional    string    query    标识关键操作通知名称。 在不传入该字段的情况下，将查询当前租户所有的关键操作通知。
```

## 请求示例

```bash
hcloud CTS ListNotifications --cli-profile=profileName --project_id=value --notification_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notifications.[N].notification_name
    string    标识关键操作名称。
  notifications.[N].operation_type
    string    标识操作类型。
    目前支持的操作类型有完整类型(complete)和自定义类型(customized)。
    完整类型下，CTS发送通知的对象为已对接服务的所有事件。
    自定义类型下，CTS发送通知的对象是在operations列表中指定的事件。
  notifications.[N].agency_name
    string    云服务委托名称。
  notifications.[N].operations.[N].service_type
    string    标识云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
    已对接的云服务列表参见《云审计服务用户指南》“支持的服务”章节。
  notifications.[N].operations.[N].resource_type
    string    标识资源类型。
  notifications.[N].operations.[N].trace_names.[N]
    array<string>    标识事件名称。
  notifications.[N].notify_user_list.[N].user_group
    string    IAM用户组。
  notifications.[N].notify_user_list.[N].user_list.[N]
    array<string>    IAM用户。
  notifications.[N].status
    string    标识关键操作通知状态，包括正常(enabled)，停止(disabled)两种状态。
  notifications.[N].topic_id
    string    消息通知服务的topic_urn或者函数工作流的func_urn。
    - 消息通知服务的topic_urn可以通过消息通知服务的查询主题列表API获取，示例：urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2。
    - 函数工作流的func_urn可以通过函数工作流的获取函数列表API获取，示例：urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test。
  notifications.[N].notification_id
    string    关键操作通知的唯一标识。
  notifications.[N].notification_type
    string    关键操作通知类型，根据topic_id区分为消息通知服务(smn)和函数工作流(fun)。
  notifications.[N].project_id
    string    项目ID。
  notifications.[N].create_time
    integer    关键操作通知创建时间戳。
  notifications.[N].filter.condition
    string    多条件关系。
    - AND 表示所有过滤条件满足后生效。
    - OR 表示有任意一个条件满足时生效。
  notifications.[N].filter.is_support_filter
    boolean    是否打开高级筛选开关。
  notifications.[N].filter.rule.[N]
    array<string>    高级过滤条件规则，示例如下："key != value"，格式为：字段 规则 值。
    -字段取值范围：api_version,code,trace_rating,trace_type,resource_id,resource_name。
    -规则：!= 或 =。
    - 值：api_version正则约束：^(a-zA-Z0-9_-.){1,64}$；code：最小长度1，最大长度256；trace_rating枚举值："normal", "warning", "incident"；trace_type枚举值："ConsoleAction", "ApiCall", "SystemAction"；resource_id：最小长度1，最大长度350；resource_name：最小长度1，最大长度256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "notifications": [
    {
      "create_time": 1633933167385,
      "notification_id": "0b98e1c2-2fd6-4e33-a355-f9e12eaab88a",
      "notification_name": "test2",
      "notification_type": "smn",
      "notify_user_list": [
        {
          "user_group": "admin",
          "user_list": [
            "test1",
            "test2"
          ]
        },
        {
          "user_group": "CTS view",
          "user_list": [
            "test3",
            "test4"
          ]
        }
      ],
      "operation_type": "customized",
      "operations": [
        {
          "resource_type": "tracker",
          "service_type": "CTS",
          "trace_names": [
            "createTracker"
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
            "createPolicyGroup",
            "updatePolicyGroup",
            "deletePolicyGroup"
          ]
        }
      ],
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "topic_id": "urn:smn:{regionid}:24edf66e79d04187acb99a463e610764:test"
    },
    {
      "create_time": 1633924057706,
      "notification_id": "6d4a09bb-aa8e-40db-9e87-0d5e203823a8",
      "notification_name": "test1",
      "notification_type": "smn",
      "notify_user_list": [
        {
          "user_group": "admin",
          "user_list": [
            "test1",
            "test2"
          ]
        },
        {
          "user_group": "CTS view",
          "user_list": [
            "test3",
            "test4"
          ]
        }
      ],
      "operation_type": "complete",
      "operations": [],
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "disabled"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
