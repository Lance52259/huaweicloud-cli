# UpdateSubscriptionTarget

更新事件订阅目标定义。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/subscriptions/{{subscription_id}}/targets/{{target_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subscription_id
    required    string    path    事件订阅ID
  --target_id
    required    string    path    事件订阅目标ID
  --enterprise_project_id
    optional    string    query    创建订阅时所使用的企业项目id
  --name
    required    string    body    订阅的事件目标名称
  --provider_type
    required    string    body    订阅的事件目标的提供方类型
  --transform.type
    required    string    body    转换规则类型
  --apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    optional    boolean    body    是否加密
  --apigw_detail.invocation_http_parameters.header_parameters.[N].key
    optional    string    body    header的key值
  --apigw_detail.invocation_http_parameters.header_parameters.[N].value
    optional    string    body    deader的value值
  --apigw_detail.url
    optional    string    body    目标url
  --connection_id
    optional    string    body    订阅的事件目标使用的目标链接ID
  --dead_letter_queue.connection_id
    optional    string    body    目标连接id
  --dead_letter_queue.instance_id
    optional    string    body    实例id
  --dead_letter_queue.topic
    optional    string    body    主题
  --dead_letter_queue.type
    optional    string    body    队列类型
  --detail
    optional    object    body    订阅的事件目标参数列表，该字段序列化后总长度不超过1024字节，函数(urn、invoke_type、agency_name)、函数流（workflow_id、agency_name）、webhook（url）订阅目标必填，其中函数、函数流委托名称必填
  --eg_detail.agency_name
    optional    string    body    委托名称
  --eg_detail.cross_account
    optional    boolean    body    跨账号开关
  --eg_detail.cross_region
    optional    boolean    body    跨region开关
  --eg_detail.target_channel_id
    optional    string    body    目标通道id
  --eg_detail.target_project_id
    optional    string    body    目标项目id
  --eg_detail.target_region
    optional    string    body    目标region
  --id
    optional    string    body    订阅目标ID，需保证全局唯一，由小写字母、数字、中划线组成，必须字母或数字开头。 更新订阅场景时，指定ID的订阅目标存在时则进行更新，否则进行创建； 创建订阅目标场景时，指定ID作为待创建的订阅目标对象ID，未指定时由系统自动生成。 更新订阅目标时，此字段忽略；
  --kafka_detail.keyTransform.template
    optional    string    body    键值规则模板，键值规则为VARIABLE时必填
  --kafka_detail.keyTransform.type
    optional    string    body    键值规则类型
  --kafka_detail.keyTransform.value
    optional    string    body    键值规则，键值规则为VARIABLE，CONSTANT时必填
  --kafka_detail.topic
    optional    string    body    主题
  --retry_times
    optional    integer    body    重试次数
  --smn_detail.agency_name
    optional    string    body    委托名称
  --smn_detail.subject_transform.template
    optional    string    body    标题规则模板，键值规则为VARIABLE时必填
  --smn_detail.subject_transform.type
    optional    string    body    标题规则类型
  --smn_detail.subject_transform.value
    optional    string    body    标题规则
  --smn_detail.urn
    optional    string    body    主题urn
  --transform.template
    optional    string    body    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  --transform.value
    optional    string    body    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG UpdateSubscriptionTarget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG UpdateSubscriptionTarget --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
  },
  "path": {
    "project_id": "value",
    "subscription_id": "value",
    "target_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG UpdateSubscriptionTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    订阅目标ID
  name
    string    订阅的事件目标名称
  provider_type
    string    订阅的事件目标的提供方类型
  connection_id
    string    订阅的事件目标使用的目标链接ID
  detail
    object    订阅的事件目标参数列表
  kafka_detail.topic
    string    主题
  kafka_detail.keyTransform.type
    string    键值规则类型
  kafka_detail.keyTransform.value
    string    键值规则，键值规则为VARIABLE，CONSTANT时必填
  kafka_detail.keyTransform.template
    string    键值规则模板，键值规则为VARIABLE时必填
  smn_detail.urn
    string    主题urn
  smn_detail.agency_name
    string    委托名称
  smn_detail.subject_transform.type
    string    标题规则类型
  smn_detail.subject_transform.value
    string    标题规则
  smn_detail.subject_transform.template
    string    标题规则模板，键值规则为VARIABLE时必填
  eg_detail.target_project_id
    string    目标项目id
  eg_detail.target_channel_id
    string    目标通道id
  eg_detail.target_region
    string    目标region
  eg_detail.cross_region
    boolean    跨region开关
  eg_detail.cross_account
    boolean    跨账号开关
  eg_detail.agency_name
    string    委托名称
  apigw_detail.url
    string    目标url
  apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    是否加密
  apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    header的key值
  apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    deader的value值
  retry_times
    integer    重试次数
  transform.type
    string    转换规则类型
  transform.value
    string    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
  transform.template
    string    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  dead_letter_queue.type
    string    队列类型
  dead_letter_queue.instance_id
    string    实例id
  dead_letter_queue.connection_id
    string    目标连接id
  dead_letter_queue.topic
    string    主题
  created_time
    string    创建时间
  updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
