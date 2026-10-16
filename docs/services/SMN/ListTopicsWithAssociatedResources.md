# ListTopicsWithAssociatedResources

查询Topic及Topic关联资源信息列表，关联资源信息随业务演进会持续扩展。Topic列表默认按照创建时间进行降序排列。分页查询可以指定offset以及limit。如果不存在Topic，则返回空列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics-with-associated-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目id。
  --fuzzy_display_name
    optional    string    query    检索的主题显示名。模糊匹配。参数字节长度不能大于192字节。
  --fuzzy_name
    optional    string    query    检索的主题名称，模糊匹配。
  --limit
    optional    integer    query    查询的数量限制。
    
    取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --name
    optional    string    query    检索的主题名称，完全匹配。
  --offset
    optional    integer    query    偏移量。
    
    偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --topic_id
    optional    string    query    检索的主题ID，完全匹配。
```

## 请求示例

1. 执行 `hcloud SMN ListTopicsWithAssociatedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN ListTopicsWithAssociatedResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fuzzy_display_name": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "topic_id": "value"
  }
}
```

```bash
hcloud SMN ListTopicsWithAssociatedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  topic_count
    integer    返回的Topic个数。该参数不受offset和limit影响，即返回的是您账户下所有的Topic个数。
  topics.[N].topic_urn
    string    Topic的唯一的资源标识。
  topics.[N].name
    string    创建topic的名字。
  topics.[N].display_name
    string    Topic的显示名，推送邮件消息时，作为邮件发件人显示。
  topics.[N].push_policy
    integer    消息推送的策略，该属性目前不支持修改，后续将支持修改。0表示发送失败，保留到失败队列，1表示直接丢弃发送失败的消息。
  topics.[N].enterprise_project_id
    string    企业项目ID。
  topics.[N].topic_id
    string    主题ID。
  topics.[N].create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  topics.[N].update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  topics.[N].tags.[N].key
    string    键。
    
    - 最大长度128个unicode字符。
    
    - key不能为空。
  topics.[N].tags.[N].value
    string    值。
    
    - 每个值最大长度256个unicode字符。
  topics.[N].attributes.access_policy
    string    topic的访问策略
  topics.[N].attributes.create_time
    string    topic的访问策略创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  topics.[N].attributes.update_time
    string    topic的访问策略更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  topics.[N].logtanks.[N].id
    string    云日志信息唯一的资源标识。
  topics.[N].logtanks.[N].log_group_id
    string    云日志服务日志组ID。
  topics.[N].logtanks.[N].log_stream_id
    string    云日志服务日志流ID。
  topics.[N].logtanks.[N].create_time
    string    创建时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  topics.[N].logtanks.[N].update_time
    string    更新时间。时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "topic_count": 1,
  "topics": [
    {
      "attributes": {
        "access_policy": "{\"Version\":\"2016-09-07\",\"Id\":\"__default_policy_ID\",\"Statement\":[{\"Sid\":\"__user_pub_0\",\"Effect\":\"Allow\",\"Principal\":[{\"CSP\":[\"urn:csp:iam::93dc1b4697ac493d9b7d089569f86b32:root\"]}],\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"},{\"Sid\":\"__org_path_pub_0\",\"Effect\":\"Allow\",\"Principal\":{\"OrgPath\":[\"o-bf966fe82ebb4d35d68b791729228788/r-001ebf32880a13eabfc8e1c37eee3ae9/ou-0dbfffe92fd92ddb35feff9b4079459c\"]},\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"},{\"Sid\":\"__service_pub_0\",\"Effect\":\"Allow\",\"Principal\":{\"Service\":[\"obs\"]},\"Action\":[\"SMN:Publish\",\"SMN:QueryTopicDetail\"],\"Resource\":\"urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:aaa\"}]}",
        "create_time": "2016-08-01T02:16:38",
        "update_time": "2016-08-01T02:16:38"
      },
      "create_time": "2016-08-02T08:22:18Z",
      "display_name": "testtest",
      "enterprise_project_id": "0",
      "logtanks": [
        {
          "create_time": "2022-10-10T09:00:00Z",
          "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
          "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
          "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
          "update_time": "2022-10-10T09:00:00Z"
        }
      ],
      "name": "test_topic_v1",
      "push_policy": 0,
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value3"
        }
      ],
      "topic_id": "84698185946d44d08431aa441d8e2cf2",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic_v2",
      "update_time": "2016-08-02T08:22:18Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
