# ListSubCustomers

查询子用户信息

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/customers/sub-customers`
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
  --sub_customer_id
    optional    string    query    子用户id
  --sub_customer_name
    optional    string    query    子用户名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OSM ListSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListSubCustomers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "sub_customer_id": "value",
    "sub_customer_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OSM ListSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sub_customer_infos.[N].mobile
    string    手机号（匿名化）
  sub_customer_infos.[N].email
    string    邮箱（匿名化）
  sub_customer_infos.[N].customer_id
    string    客户id
  sub_customer_infos.[N].domain_id
    string    主账号id
  sub_customer_infos.[N].customer_name
    string    客户名称（匿名化）
  sub_customer_infos.[N].area_code
    string    国家码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sub_customer_infos": [
    {
      "area_code": "string",
      "customer_id": "string",
      "customer_name": "string",
      "domain_id": "string",
      "email": "string",
      "mobile": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
