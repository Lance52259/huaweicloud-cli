# ListSatisfactionDimensions

工单满意度分类列表

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/config/satisfaction-dimensions`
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
hcloud OSM ListSatisfactionDimensions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  satisfaction_dimension_list.[N].value
    integer    总的分数
  satisfaction_dimension_list.[N].satisfaction_id
    integer    满意度id
  satisfaction_dimension_list.[N].satisfaction_name
    string    满意度名称
  satisfaction_dimension_list.[N].satisfaction_desc
    string    满意度描述
  satisfaction_dimension_list.[N].per_value
    integer    每格的分数
  satisfaction_dimension_list.[N].sat_category_id
    string    满意度分类id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "satisfaction_dimension_list": [
    {
      "per_value": 1,
      "sat_category_id": "1",
      "satisfaction_desc": "产品的稳定性",
      "satisfaction_id": 1,
      "satisfaction_name": "产品稳定性",
      "value": 5
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
