# ListSubscriptions

查询事件订阅列表，支持指定事件通道。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    optional    string    query    指定查询的事件通道ID
  --connection_id
    optional    string    query    目标连接 id
  --enterprise_project_id
    optional    string    query    创建订阅时所使用的企业项目id
  --fuzzy_name
    optional    string    query    指定查询的事件订阅名称，模糊匹配
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --name
    optional    string    query    指定查询的事件订阅名称，精准匹配
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
```

## 请求示例

1. 执行 `hcloud EG ListSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "channel_id": "value",
    "connection_id": "value",
    "enterprise_project_id": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud EG ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    订阅ID
  items.[N].name
    string    订阅名称
  items.[N].description
    string    订阅描述
  items.[N].type
    string    类型
  items.[N].status
    string    状态
  items.[N].channel_id
    string    通道ID
  items.[N].channel_name
    string    通道名称
  items.[N].used.[N].resource_id
    string    关联资源ID
  items.[N].used.[N].owner
    string    管理租户账号
  items.[N].used.[N].description
    string    描述
  items.[N].sources.[N].id
    string    订阅源ID
  items.[N].sources.[N].name
    string    订阅的事件源名称
  items.[N].sources.[N].provider_type
    string    订阅的事件源的提供方类型
  items.[N].sources.[N].detail
    object    订阅的事件源参数列表
  items.[N].sources.[N].filter
    object    订阅事件源的匹配过滤规则
  items.[N].sources.[N].created_time
    string    创建时间
  items.[N].sources.[N].updated_time
    string    更新时间
  items.[N].targets.[N].id
    string    订阅目标ID
  items.[N].targets.[N].name
    string    订阅的事件目标名称
  items.[N].targets.[N].provider_type
    string    订阅的事件目标的提供方类型
  items.[N].targets.[N].connection_id
    string    订阅的事件目标使用的目标链接ID
  items.[N].targets.[N].detail
    object    订阅的事件目标参数列表
  items.[N].targets.[N].kafka_detail.topic
    string    主题
  items.[N].targets.[N].kafka_detail.keyTransform.type
    string    键值规则类型
  items.[N].targets.[N].kafka_detail.keyTransform.value
    string    键值规则，键值规则为VARIABLE，CONSTANT时必填
  items.[N].targets.[N].kafka_detail.keyTransform.template
    string    键值规则模板，键值规则为VARIABLE时必填
  items.[N].targets.[N].smn_detail.urn
    string    主题urn
  items.[N].targets.[N].smn_detail.agency_name
    string    委托名称
  items.[N].targets.[N].smn_detail.subject_transform.type
    string    标题规则类型
  items.[N].targets.[N].smn_detail.subject_transform.value
    string    标题规则
  items.[N].targets.[N].smn_detail.subject_transform.template
    string    标题规则模板，键值规则为VARIABLE时必填
  items.[N].targets.[N].eg_detail.target_project_id
    string    目标项目id
  items.[N].targets.[N].eg_detail.target_channel_id
    string    目标通道id
  items.[N].targets.[N].eg_detail.target_region
    string    目标region
  items.[N].targets.[N].eg_detail.cross_region
    boolean    跨region开关
  items.[N].targets.[N].eg_detail.cross_account
    boolean    跨账号开关
  items.[N].targets.[N].eg_detail.agency_name
    string    委托名称
  items.[N].targets.[N].apigw_detail.url
    string    目标url
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    是否加密
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    header的key值
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    deader的value值
  items.[N].targets.[N].retry_times
    integer    重试次数
  items.[N].targets.[N].transform.type
    string    转换规则类型
  items.[N].targets.[N].transform.value
    string    常量类型规则时，字段为常量内容定义；
    变量类型规则时，为变量定义，内容必须为JsonObject字符串。
    变量最多支持100个，且不支持嵌套结构定义；
    变量名由字母、数字、点、下划线和中划线组成，必须字母或数字开头不能以HC.开头，长度不超过64个字符；
    变量值表达式支持常量或JsonPath表达式，字符串长度不超过1024个字符。
  items.[N].targets.[N].transform.template
    string    变量类型规则时，规则内容的模板定义，支持对已定义变量的引用。
  items.[N].targets.[N].dead_letter_queue.type
    string    队列类型
  items.[N].targets.[N].dead_letter_queue.instance_id
    string    实例id
  items.[N].targets.[N].dead_letter_queue.connection_id
    string    目标连接id
  items.[N].targets.[N].dead_letter_queue.topic
    string    主题
  items.[N].targets.[N].created_time
    string    创建时间
  items.[N].targets.[N].updated_time
    string    更新时间
  items.[N].created_time
    string    创建时间
  items.[N].updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
