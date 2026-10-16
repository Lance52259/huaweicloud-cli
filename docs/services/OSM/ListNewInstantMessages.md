# ListNewInstantMessages

轮询查询即时消息接口

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases/instant-messages`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --case_ids
    required    array<string>    query    工单id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
  --last_message_time_id
    optional    string    query    上次查询留言的时间
```

## 请求示例

1. 执行 `hcloud OSM ListNewInstantMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListNewInstantMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "case_ids": [
      "value1"
    ],
    "group_id": "value",
    "last_message_time_id": "value"
  }
}
```

```bash
hcloud OSM ListNewInstantMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  imstatus.[N].status
    integer    状态
  imstatus.[N].incident_id
    string    工单id
  immsg.[N].incident_id
    string    工单id
  immsg.[N].message_list.[N].type
    integer    类型，0客户留言 1华为工程师留言
  immsg.[N].message_list.[N].replier_type
    integer    回复人类型，0客户留言 1华为工程师留言 2第三方留言
  immsg.[N].message_list.[N].replier
    string    回复人id
  immsg.[N].message_list.[N].content
    string    留言内容
  immsg.[N].message_list.[N].create_time
    string    创建时间
  immsg.[N].message_list.[N].replier_name
    string    回复人名称
  immsg.[N].message_list.[N].is_first_message
    integer    是否是第一条留言
  immsg.[N].message_list.[N].iam_user_type
    integer    子用户类型
  immsg.[N].message_list.[N].accessory_list.[N].accessory_id
    string    附件id
  immsg.[N].message_list.[N].accessory_list.[N].file_actual_name
    string    附件实际名称
  last_message_time_id
    string    上次查询留言时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "immsg": [
    {
      "incident_id": null,
      "message_list": [
        {
          "accessory_list": [
            {
              "accessory_id": "123",
              "file_actual_name": "test"
            }
          ],
          "content": "test",
          "create_time": "2020-07-09 00:00:00",
          "iam_user_type": 0,
          "is_first_message": 1,
          "replier": "test",
          "replier_name": "test",
          "type": 0
        }
      ]
    }
  ],
  "imstatus": [
    {
      "incident_id": null,
      "status": null
    }
  ],
  "last_message_time_id": 1594296177490
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
