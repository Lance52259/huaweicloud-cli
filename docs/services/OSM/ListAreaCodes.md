# ListAreaCodes

查询国家码，用于提交工单页面填写联系方式使用

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/config/area-codes`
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
hcloud OSM ListAreaCodes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  area_code_list.[N].id
    integer    唯一id
  area_code_list.[N].area_code
    string    国家码
  area_code_list.[N].area_name
    string    国家名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_code_list": [
    {
      "area_code": "86",
      "area_name": "中国",
      "id": 1
    },
    {
      "area_code": "354",
      "area_name": "冰岛",
      "id": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
