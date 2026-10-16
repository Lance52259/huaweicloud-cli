# ShowAuthorizationDetail

查询授权详情

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/authorizations/{{authorization_id}}`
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
  --authorization_id
    required    string    path    授权id
  --group_id
    optional    string    query    华为云IAM组id，同组其他工单时，该id必传
```

## 请求示例

1. 执行 `hcloud OSM ShowAuthorizationDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ShowAuthorizationDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "authorization_id": "value"
  },
  "query": {
    "group_id": "value"
  }
}
```

```bash
hcloud OSM ShowAuthorizationDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    授权id
  status
    integer    授权状态
  incident_id
    string    工单id
  simple_description
    string    简要描述
  resource_type_id
    string    授权资源类型id
  resource_type_name
    string    授权资源类型名称
  visit_type_id
    string    授权访问类型id
  visit_type_name
    string    授权访问类型名称
  auth_effective_time
    string    授权生效时间
  auth_expire_time
    string    授权到期时间
  reject_reason
    string    拒绝原因
  incident_auth_detail_list.[N].id
    integer    授权详情id
  incident_auth_detail_list.[N].port
    integer    端口
  incident_auth_detail_list.[N].account
    string    账户
  incident_auth_detail_list.[N].type
    integer    授权详情类型，0控制台 1主机资源
  incident_auth_detail_list.[N].instance_id
    string    实例id
  incident_auth_detail_list.[N].instance_name
    string    实例名称
  incident_auth_detail_list.[N].region_id
    string    区域id
  xcustomer_name
    string    子账号名称
  auth_handler_name
    string    授权处理人名称
  agency_name
    string    委托名称
  auth_describe
    string    授权描述
  content_type_id
    string    授权内容Id
  content_type_name
    string    授权内容名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": null,
  "auth_describe": "test",
  "auth_effective_time": "2020-07-07T09:33:43.000Z",
  "auth_expire_time": "2020-07-07T09:33:43.000Z",
  "auth_handler_name": "test",
  "content_type_id": "123",
  "content_type_name": "密钥",
  "id": "123",
  "incident_auth_detail_list": [
    {
      "account": "test",
      "id": 123,
      "instance_id": "",
      "instance_name": "",
      "port": 22,
      "region_id": "",
      "type": 0
    }
  ],
  "incident_id": "test-123",
  "reject_reason": null,
  "resource_type_id": "2",
  "resource_type_name": "华为云账号",
  "simple_description": "test",
  "status": 0,
  "visit_type_id": "4",
  "visit_type_name": "控制台登录",
  "xcustomer_name": "test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
