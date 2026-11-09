# CreateSubscription

创建事件订阅。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/subscriptions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    创建订阅时所使用的企业项目id
  --channel_id
    required    string    body    所属事件通道ID
  --name
    required    string    body    订阅名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须字母或数字开头
  --sources.[N].filter
    required    object    body    订阅事件源的匹配过滤规则, 该字段序列化后总长度不超过2048字节
  --sources.[N].name
    required    string    body    订阅的事件源名称
  --sources.[N].provider_type
    required    string    body    订阅的事件源的提供方类型
  --targets.[N].name
    required    string    body    订阅的事件目标名称
  --targets.[N].provider_type
    required    string    body    订阅的事件目标的提供方类型
  --targets.[N].transform.type
    required    string    body    转换规则类型
  --description
    optional    string    body    订阅描述
  --sources.[N].detail
    optional    object    body    订阅的事件源参数列表, 该字段序列化后总长度不超过1024字节
  --sources.[N].id
    optional    string    body    订阅源ID，需保证全局唯一。指定ID的订阅源存在时则进行更新，否则进行创建；未指定时由系统自动生成。由小写字母、数字、中划线组成，必须字母或数字开头。
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    optional    boolean    body    是否加密
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    optional    string    body    header的key值
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    optional    string    body    deader的value值
  --targets.[N].apigw_detail.url
    optional    string    body    目标url
  --targets.[N].connection_id
    optional    string    body    订阅的事件目标使用的目标链接ID
  --targets.[N].dead_letter_queue.connection_id
    optional    string    body    目标连接id
  --targets.[N].dead_letter_queue.instance_id
    optional    string    body    实例id
  --targets.[N].dead_letter_queue.topic
    optional    string    body    主题
  --targets.[N].dead_letter_queue.type
    optional    string    body    队列类型
  --targets.[N].detail
    optional    object    body    订阅的事件目标参数列表，该字段序列化后总长度不超过1024字节，函数(urn、invoke_type、agency_name)、函数流（workflow_id、agency_name）、webhook（url）订阅目标必填，其中函数、函数流委托名称必填
  --targets.[N].eg_detail.agency_name
    optional    string    body    委托名称
  --targets.[N].eg_detail.cross_account
    optional    boolean    body    跨账号开关
  --targets.[N].eg_detail.cross_region
    optional    boolean    body    跨region开关
  --targets.[N].eg_detail.target_channel_id
    optional    string    body    目标通道id
  --targets.[N].eg_detail.target_project_id
    optional    string    body    目标项目id
  --targets.[N].eg_detail.target_region
    optional    string    body    目标region
  --targets.[N].id
    optional    string    body    订阅目标ID，需保证全局唯一，由小写字母、数字、中划线组成，必须字母或数字开头。 更新订阅场景时，指定ID的订阅目标存在时则进行更新，否则进行创建； 创建订阅目标场景时，指定ID作为待创建的订阅目标对象ID，未指定时由系统自动生成。 更新订阅目标时，此字段忽略；
  --targets.[N].kafka_detail.keyTransform.template
    optional    string    body    键值规则模板，键值规则为VARIABLE时必填
  --targets.[N].kafka_detail.keyTransform.type
    optional    string    body    键值规则类型
  --targets.[N].kafka_detail.keyTransform.value
    optional    string    body    键值规则，键值规则为VARIABLE，CONSTANT时必填
  --targets.[N].kafka_detail.topic
    optional    string    body    主题
  --targets.[N].retry_times
    optional    integer    body    重试次数
  --targets.[N].smn_detail.agency_name
    optional    string    body    委托名称
  --targets.[N].smn_detail.subject_transform.template
    optional    string    body    标题规则模板，键值规则为VARIABLE时必填
  --targets.[N].smn_detail.subject_transform.type
    optional    string    body    标题规则类型
  --targets.[N].smn_detail.subject_transform.value
    optional    string    body    标题规则
  --targets.[N].smn_detail.urn
    optional    string    body    主题urn
  --targets.[N].transform.template
    optional    string    body    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  --targets.[N].transform.value
    optional    string    body    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateSubscription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateSubscription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "channel_id": "05649f9a-b324-4920-9c49-156d4cd2e546",
    "description": "this is a test subscription",
    "name": "test-subscription",
    "sources": [
      {
        "detail": {
          "name": "name"
        },
        "filter": {
          "data": {
            "count": [
              {
                "op": "NumberIn",
                "values": [
                  1,
                  2
                ]
              }
            ]
          }
        },
        "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
        "name": "HC.OBS",
        "provider_type": "OFFICIAL"
      }
    ],
    "targets": [
      {
        "apigw_detail": {
          "invocation_http_parameters": {
            "header_parameters": [
              {
                "is_value_secret": false,
                "key": "test-key",
                "value": "test-value"
              }
            ]
          },
          "url": "https://dms.cn-north-4.myhuaweicloud.com/testaaa"
        },
        "connection_id": "456eekj3-778u-4tyu-dfrt-er55e37f667t",
        "dead_letter_queue": {
          "connection_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
          "instance_id": "ff0e3f10-fcab-4c3a-84bb-cf5a8b6f7722",
          "topic": "topic",
          "type": "KAFKA"
        },
        "detail": {
          "agency_name": "EG_TARGET_AGENCY",
          "invoke_type": "ASYNC",
          "url": "http://10.213.96.90:8080/t/nodeapp/trigger-hello-nodejs",
          "urn": "urn:fss:cn-north-7:bac852160cc743158936edaab6dda813:function:default:gxtestjava:latest",
          "workflow_id": "86afc904-0019-46c8-baed-0225967c1b98"
        },
        "eg_detail": {
          "agency_name": "EG_TARGET_AGENCY",
          "cross_account": true,
          "cross_region": true,
          "target_channel_id": "10a79a30-bd4a-4955-a3ec-d62dc799347b",
          "target_project_id": "c5be311886934b7c8afb4f8970376130",
          "target_region": "cn-north-test"
        },
        "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
        "kafka_detail": {
          "keyTransform": {
            "template": "string",
            "type": "NONE",
            "value": "string"
          },
          "topic": "8516d278-268a-4a8b-8766-9bf9b3302f43"
        },
        "name": "WEBHOOK",
        "provider_type": "CUSTOM",
        "retry_times": 16,
        "smn_detail": {
          "agency_name": "EG_SMN_PUBLISHER_AGENCY",
          "subject_transform": {
            "template": "string",
            "type": "VARIABLE",
            "value": "string"
          },
          "urn": "urn:smn:cn-north-7:bac852160cc743158936edaab6dda813:122"
        },
        "transform": {
          "template": "{\"contant_boolean\": ${contant_boolean},\"contant_string\": \"${contant_string!\\\"default\\\"}\",\"varaible_string\": \"${contant_boolean}\",\"varaible_json_object\": ${varaible_json_object!\"null\"}}",
          "type": "VARIABLE",
          "value": "{\"contant_boolean\": true,\"contant_string\": \"constant\",\"varaible_string\": \"$.data.string\",\"varaible_json_object\": \"$.data.object\"}"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    订阅ID
  name
    string    订阅名称
  description
    string    订阅描述
  type
    string    类型
  status
    string    状态
  channel_id
    string    通道ID
  channel_name
    string    通道名称
  used.[N].resource_id
    string    关联资源ID
  used.[N].owner
    string    管理租户账号
  used.[N].description
    string    描述
  sources.[N].id
    string    订阅源ID
  sources.[N].name
    string    订阅的事件源名称
  sources.[N].provider_type
    string    订阅的事件源的提供方类型
  sources.[N].detail
    object    订阅的事件源参数列表
  sources.[N].filter
    object    订阅事件源的匹配过滤规则
  sources.[N].created_time
    string    创建时间
  sources.[N].updated_time
    string    更新时间
  targets.[N].id
    string    订阅目标ID
  targets.[N].name
    string    订阅的事件目标名称
  targets.[N].provider_type
    string    订阅的事件目标的提供方类型
  targets.[N].connection_id
    string    订阅的事件目标使用的目标链接ID
  targets.[N].detail
    object    订阅的事件目标参数列表
  targets.[N].kafka_detail.topic
    string    主题
  targets.[N].kafka_detail.keyTransform.type
    string    键值规则类型
  targets.[N].kafka_detail.keyTransform.value
    string    键值规则，键值规则为VARIABLE，CONSTANT时必填
  targets.[N].kafka_detail.keyTransform.template
    string    键值规则模板，键值规则为VARIABLE时必填
  targets.[N].smn_detail.urn
    string    主题urn
  targets.[N].smn_detail.agency_name
    string    委托名称
  targets.[N].smn_detail.subject_transform.type
    string    标题规则类型
  targets.[N].smn_detail.subject_transform.value
    string    标题规则
  targets.[N].smn_detail.subject_transform.template
    string    标题规则模板，键值规则为VARIABLE时必填
  targets.[N].eg_detail.target_project_id
    string    目标项目id
  targets.[N].eg_detail.target_channel_id
    string    目标通道id
  targets.[N].eg_detail.target_region
    string    目标region
  targets.[N].eg_detail.cross_region
    boolean    跨region开关
  targets.[N].eg_detail.cross_account
    boolean    跨账号开关
  targets.[N].eg_detail.agency_name
    string    委托名称
  targets.[N].apigw_detail.url
    string    目标url
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    是否加密
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    header的key值
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    deader的value值
  targets.[N].retry_times
    integer    重试次数
  targets.[N].transform.type
    string    转换规则类型
  targets.[N].transform.value
    string    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
  targets.[N].transform.template
    string    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  targets.[N].dead_letter_queue.type
    string    队列类型
  targets.[N].dead_letter_queue.instance_id
    string    实例id
  targets.[N].dead_letter_queue.connection_id
    string    目标连接id
  targets.[N].dead_letter_queue.topic
    string    主题
  targets.[N].created_time
    string    创建时间
  targets.[N].updated_time
    string    更新时间
  created_time
    string    创建时间
  updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channel_id": "05649f9a-b324-4920-9c49-156d4cd2e546",
  "channel_name": "channel006",
  "created_time": "2021-12-09 09:00:00",
  "description": "this is a test subscription",
  "id": "23709d68-54d5-423b-a6be-03302e893152",
  "name": "test-subscription",
  "sources": [
    {
      "created_time": "2021-12-09 09:00:00",
      "detail": {
        "name": "name"
      },
      "filter": {
        "data": {
          "count": [
            {
              "op": "NumberIn",
              "values": [
                1,
                2
              ]
            }
          ]
        }
      },
      "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
      "name": "HC.OBS",
      "provider_type": "OFFICIAL",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "status": "CREATED",
  "targets": [
    {
      "apigw_detail": {
        "invocation_http_parameters": {
          "header_parameters": [
            {
              "is_value_secret": false,
              "key": "test-key",
              "value": "test-value"
            }
          ]
        },
        "url": "https://dms.cn-north-4.myhuaweicloud.com/testaaa"
      },
      "connection_id": "456eekj3-778u-4tyu-dfrt-er55e37f667t",
      "created_time": "2021-12-09 09:00:00",
      "dead_letter_queue": {
        "connection_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
        "instance_id": "ff0e3f10-fcab-4c3a-84bb-cf5a8b6f7722",
        "topic": "topic",
        "type": "KAFKA"
      },
      "detail": {
        "url": "http://10.213.96.90:8080/t/nodeapp/trigger-hello-nodejs"
      },
      "eg_detail": {
        "agency_name": "EG_TARGET_AGENCY",
        "cross_account": true,
        "cross_region": true,
        "target_channel_id": "10a79a30-bd4a-4955-a3ec-d62dc799347b",
        "target_project_id": "c5be311886934b7c8afb4f8970376130",
        "target_region": "cn-north-test"
      },
      "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
      "kafka_detail": {
        "keyTransform": {
          "template": "string",
          "type": "NONE",
          "value": "string"
        },
        "topic": "8516d278-268a-4a8b-8766-9bf9b3302f43"
      },
      "name": "WEBHOOK",
      "provider_type": "CUSTOM",
      "retry_times": 16,
      "smn_detail": {
        "agency_name": "EG_SMN_PUBLISHER_AGENCY",
        "subject_transform": {
          "template": "string",
          "type": "VARIABLE",
          "value": "string"
        },
        "urn": "urn:smn:cn-north-7:bac852160cc743158936edaab6dda813:122"
      },
      "transform": {
        "template": "{\"contant_boolean\": ${contant_boolean},\"contant_string\": \"${contant_string!\\\"default\\\"}\",\"varaible_string\": \"${contant_boolean}\",\"varaible_json_object\": ${varaible_json_object!\"null\"}}",
        "type": "VARIABLE",
        "value": "{\"contant_boolean\": true,\"contant_string\": \"constant\",\"varaible_string\": \"$.data.string\",\"varaible_json_object\": \"$.data.object\"}"
      },
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "type": "EVENT",
  "updated_time": "2021-12-09 09:00:00",
  "used": [
    {
      "description": null,
      "owner": "op_svc_obs",
      "resource_id": "23709d68-54d5-423b-a6be-03302e893152"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
