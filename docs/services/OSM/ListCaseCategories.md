# ListCaseCategories

查询工单类目列表

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/config/categories`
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
```

## 请求示例

```bash
hcloud OSM ListCaseCategories --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  incident_sub_type_list.[N].incident_sub_type_id
    string    工单子类型id
  incident_sub_type_list.[N].incident_sub_type_name
    string    工单子类型名称
  incident_sub_type_list.[N].incident_product_category_list.[N].incident_product_category_id
    string    产品类型id
  incident_sub_type_list.[N].incident_product_category_list.[N].incident_product_category_name
    string    产品类型名称
  incident_sub_type_list.[N].incident_product_category_list.[N].incident_product_category_desc
    string    产品类型描述
  incident_sub_type_list.[N].incident_product_category_list.[N].incident_product_category_acronym
    string    产品类型简称
  incident_sub_type_list.[N].incident_product_category_list.[N].can_use_support_plan
    boolean    是否可以使用支持计划权益
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incident_sub_type_list": [
    {
      "incident_product_category_list": [
        {
          "can_use_support_plan": 1,
          "incident_product_category_acronym": "ECS",
          "incident_product_category_desc": "虚拟机",
          "incident_product_category_id": "123",
          "incident_product_category_name": "弹性计算云"
        }
      ],
      "incident_sub_type_id": "123",
      "incident_sub_type_name": "计算类"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
