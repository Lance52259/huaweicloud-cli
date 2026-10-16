# ListCases

查询工单列表接口

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/cases`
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
  --app_key
    optional    string    query    app关键字查询
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
  --incident_id
    optional    string    query    工单id
  --incident_status
    optional    string    query    状态列表
  --label_id_list
    optional    array<string>    query    标签列表，最多支持5个
  --limit
    optional    integer    query    查询限制数量
  --offset
    optional    integer    query    查询偏移量
  --query_end_time
    optional    string    query    查询结束时间
  --query_start_time
    optional    string    query    查询开始时间
  --search_key
    optional    array<string>    query    关键字查询，支持多个空格隔开
  --status
    optional    integer    query    状态
    0：待受理
    1：处理中
    2：待确认结果
    3：已完成
    4：已撤销
    5：暂停
    12：无效
    17： 待反馈
  --x_customer_id
    optional    string    query    子用户id
  --x_customer_name
    optional    string    query    子用户名称
```

## 请求示例

1. 执行 `hcloud OSM ListCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListCases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_key": "value",
    "group_id": "value",
    "incident_id": "value",
    "incident_status": "value",
    "label_id_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "query_end_time": "value",
    "query_start_time": "value",
    "search_key": [
      "value1"
    ],
    "status": 1,
    "x_customer_id": "value",
    "x_customer_name": "value"
  }
}
```

```bash
hcloud OSM ListCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  incident_info_list.[N].xcustomer_id
    string    子用户id
  incident_info_list.[N].xcustomer_name
    string    子用户名称
  incident_info_list.[N].status
    integer    状态
    0：待受理
    1：处理中
    2：待确认结果
    3：已完成
    4：已撤销
    12：无效
    17： 待反馈
  incident_info_list.[N].incident_id
    string    工单id
  incident_info_list.[N].business_type_name
    string    问题类型名称
  incident_info_list.[N].incident_type_name
    string    工单类型名称
  incident_info_list.[N].product_category_name
    string    产品类型名称
  incident_info_list.[N].incident_service_type
    string    服务类型
  incident_info_list.[N].customer_id
    string    客户id
  incident_info_list.[N].dc_name
    string    区域名称
  incident_info_list.[N].simple_description
    string    简要描述
  incident_info_list.[N].root_cause
    string    问题归属方
  incident_info_list.[N].resolution
    string    解决方案
  incident_info_list.[N].create_time
    string    创建时间
  incident_info_list.[N].confirmed_time
    string    解决时间
  incident_info_list.[N].label_list.[N].label_id
    integer    标签id
  incident_info_list.[N].label_list.[N].name
    string    标签描述
  incident_info_list.[N].label_list.[N].color
    string    颜色id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incident_info_list": [
    {
      "business_type_name": "string",
      "confirmed_time": "string",
      "create_time": "string",
      "customer_id": "string",
      "dc_name": "string",
      "incident_id": "string",
      "incident_service_type": "string",
      "incident_type_name": "string",
      "label_list": [
        {
          "color": "string",
          "label_id": 0,
          "name": "string"
        }
      ],
      "product_category_name": "string",
      "resolution": "string",
      "root_cause": "string",
      "simple_description": "string",
      "status": 0,
      "xcustomer_id": "string",
      "xcustomer_name": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
