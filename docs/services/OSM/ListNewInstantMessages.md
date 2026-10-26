# ListNewInstantMessages

轮询查询即时消息接口

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases/instant-messages`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OSM ListNewInstantMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListNewInstantMessages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OSM ListNewInstantMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
