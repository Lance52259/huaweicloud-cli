# ShowEvent

查询指定事件id的防护事件详情

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/event/{{eventid}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    客户端IP所属地理位置展示语言，默认值为en-us
    **约束限制：**
    不涉及
    **取值范围：**
    - zh-cn 中文
    - en-us 英文
    **默认取值：**
    en-us
  --eventid
    required    string    path    **参数解释：**
    防护事件id,通过调用查询攻击事件列表(ListEvent)接口获取防护事件id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
```

## 请求示例

```bash
hcloud WAF ShowEvent --cli-profile=profileName --project_id=value --eventid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    攻击事件数量
  items.[N].time
    integer    攻击发生时的时间戳（毫秒）
  items.[N].policyid
    string    策略id
  items.[N].sip
    string    源ip，Web访问者的IP地址（攻击者IP地址）
  items.[N].host
    string    域名
  items.[N].url
    string    攻击的url链接
  items.[N].attack
    string    攻击类型
  items.[N].rule
    string    命中的规则id
  items.[N].action
    string    防护动作
  items.[N].cookie
    string    攻击请求的cookie
  items.[N].headers
    object    攻击请求的headers
  items.[N].host_id
    string    被攻击的域名id
  items.[N].id
    string    防护事件id
  items.[N].payload
    string    恶意负载
  items.[N].payload_location
    string    恶意负载位置
  items.[N].region
    string    源ip地理位置
  items.[N].process_time
    integer    处理时长
  items.[N].request_line
    string    攻击请求的请求行
  items.[N].response_size
    integer    返回大小（字节）
  items.[N].response_time
    integer    响应时间（毫秒）
  items.[N].status
    string    响应码
  items.[N].request_body
    string    请求体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": "block",
      "attack": "vuln",
      "cookie": "HWWAFSESID=2a0bf76a111c93926d; HWWAFSESTIME=1650505086260",
      "headers": {
        "accept-encoding": "gzip",
        "host": "x.x.x.x:81",
        "lb-id": "68d3c435-2607-45e0-a5e2-38980544dd45",
        "ls-id": "c0d957e6-26a8-4f2e-8216-7fc9332a250f",
        "user-agent": "Mozilla/5.0 (Windows NT 10.0; rv:78.0) Gecko/20100101 CSIRTx/2022"
      },
      "host": "x.x.x.x:xxxxxx-xxx-xxx-xxx-xxxxxxxxx",
      "host_id": "e093a352fd3a4ddd994c585e2e1dda59",
      "id": "09-0000-0000-0000-12120220421093806-a60a6166",
      "payload": " /mobile/dbconfigreader.jsp",
      "payload_location": "uri",
      "policyid": "173ed802272a4b0798049d7edffeff03",
      "process_time": 0,
      "region": "Reserved IP",
      "request_body": "{}",
      "request_line": "GET /mobile/DBconfigReader.jsp",
      "response_size": 3318,
      "response_time": 0,
      "rule": "091004",
      "sip": "x.x.x.x",
      "status": "418",
      "time": 1650505086000,
      "url": "/mobile/DBconfigReader.jsp"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
