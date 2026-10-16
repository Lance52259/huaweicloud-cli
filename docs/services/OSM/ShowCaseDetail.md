# ShowCaseDetail

查询工单详情

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases/{{case_id}}`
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
  --case_id
    required    string    path    工单id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
```

## 请求示例

1. 执行 `hcloud OSM ShowCaseDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ShowCaseDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "case_id": "value"
  },
  "query": {
    "group_id": "value"
  }
}
```

```bash
hcloud OSM ShowCaseDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  incident_detail_info.xcustomer_id
    string    子用户id
  incident_detail_info.xcustomer_name
    string    子用户名称
  incident_detail_info.status
    integer    状态
    0：待受理
    1：处理中
    2：待确认结果
    3：已完成
    4：已撤销
    12：无效
    17： 待反馈
  incident_detail_info.judgement
    string    评价内容
  incident_detail_info.incident_id
    string    工单id
  incident_detail_info.business_type_name
    string    问题类型名称
  incident_detail_info.incident_type_name
    string    工单类型名称
  incident_detail_info.customer_id
    string    客户id
  incident_detail_info.dc_name
    string    区域名称
  incident_detail_info.simple_description
    string    简要描述
  incident_detail_info.source_name
    string    来源名称
  incident_detail_info.create_time
    string    创建时间
  incident_detail_info.message_list.[N].type
    integer    类型，0客户留言 1华为工程师留言
  incident_detail_info.message_list.[N].replier
    string    回复人ID
  incident_detail_info.message_list.[N].content
    string    留言内容
  incident_detail_info.message_list.[N].message_id
    string    留言id
  incident_detail_info.message_list.[N].replier_name
    string    回复人名称
  incident_detail_info.message_list.[N].create_time
    string    创建时间
  incident_detail_info.message_list.[N].is_first_message
    integer    是否是第一条留言
  incident_detail_info.message_list.[N].accessory_list.[N].accessory_id
    string    附件id
  incident_detail_info.message_list.[N].accessory_list.[N].file_actual_name
    string    附件实际名称
  incident_detail_info.incident_satisfaction.[N].value
    integer    满意度总分数
  incident_detail_info.incident_satisfaction.[N].satisfaction_id
    integer    满意度分类id
  incident_detail_info.incident_satisfaction.[N].satisfaction_value
    integer    满意度的值
  incident_detail_info.incident_satisfaction.[N].satisfaction_name
    string    满意度分类名称
  incident_detail_info.incident_satisfaction.[N].per_value
    integer    每格的分数
  incident_detail_info.incident_satisfaction.[N].sat_category_id
    string    满意度维度id
  incident_detail_info.incident_satisfaction.[N].sat_category_name
    string    满意度维度名称
  incident_detail_info.severity_name
    string    严重性名称
  incident_detail_info.business_ownership
    integer    业务归属 0华为云 1BP伙伴 2ISV
  incident_detail_info.resolve_time
    integer    解决时间
  incident_detail_info.ext_info.area_code
    string    国家码
  incident_detail_info.ext_info.remind_mobile
    string    提醒手机
  incident_detail_info.ext_info.remind_mail
    string    提醒邮箱
  incident_detail_info.ext_info.contact_type
    string    联系方式类型
  incident_detail_info.ext_info.remind_time
    string    提醒时间
  incident_detail_info.ext_info.cc_email
    string    抄送邮箱
  incident_detail_info.ext_info.commodity_id
    string    ISV商品id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incident_detail_info": {
    "business_ownership": 0,
    "business_type_name": "string",
    "create_time": "string",
    "customer_id": "string",
    "dc_name": "string",
    "ext_info": {
      "area_code": "string",
      "cc_email": "string",
      "commodity_id": "string",
      "contact_type": "string",
      "remind_mail": "string",
      "remind_mobile": "string",
      "remind_time": "string"
    },
    "incident_id": "string",
    "incident_satisfaction": [
      {
        "per_value": 0,
        "sat_category_id": "string",
        "sat_category_name": "string",
        "satisfaction_id": 0,
        "satisfaction_name": "string",
        "satisfaction_value": 0,
        "value": 0
      }
    ],
    "incident_type_name": "string",
    "judgement": "string",
    "message_list": [
      {
        "accessory_list": [
          {
            "accessory_id": "string",
            "file_actual_name": "string"
          }
        ],
        "content": "string",
        "create_time": "string",
        "is_first_message": 0,
        "message_id": "string",
        "replier": "string",
        "replier_name": "string",
        "type": 0
      }
    ],
    "resolve_time": 0,
    "severity_name": "string",
    "simple_description": "string",
    "source_name": "string",
    "status": 0,
    "xcustomer_id": "string",
    "xcustomer_name": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
