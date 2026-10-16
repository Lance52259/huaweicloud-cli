# ConfirmAuthorizations

确认授权

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`PUT /v2/servicerequest/authorizations/{{authorization_id}}`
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
  --agency_id
    optional    string    body    委托id
  --auth_detail_list.[N].account
    optional    string    body    账号
  --auth_detail_list.[N].auth_detail_id
    optional    integer    body    授权详情id
  --auth_detail_list.[N].password
    optional    string    body    密码
  --auth_detail_list.[N].port
    optional    integer    body    端口
  --auth_effective_time
    optional    integer    body    授权生效时间
  --auth_expire_time
    optional    integer    body    授权到期时间
  --group_id
    optional    string    body    华为云IAM组id，操作查询同组其他工单时，该id必传
```

## 请求示例

1. 执行 `hcloud OSM ConfirmAuthorizations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ConfirmAuthorizations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_id": "value",
    "auth_detail_list": [
      {
        "account": "value",
        "auth_detail_id": 1,
        "password": "value",
        "port": 1
      }
    ],
    "auth_effective_time": 1,
    "auth_expire_time": 1,
    "group_id": "value"
  },
  "path": {
    "authorization_id": "value"
  }
}
```

```bash
hcloud OSM ConfirmAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_id": "123456",
  "auth_detail_list": [
    {
      "account": "root",
      "auth_detail_id": 123,
      "password": "123456",
      "port": 22
    },
    {
      "account": "root",
      "auth_detail_id": 123,
      "password": 123456,
      "port": 1234
    }
  ],
  "auth_effective_time": 1592795931000,
  "auth_expire_time": 1592795931000,
  "group_id": "123456"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
