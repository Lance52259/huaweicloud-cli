# DebugApiV2

调试一个API在指定运行环境下的定义，接口调用者需要具有操作该API的权限。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/debug/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --method
    required    string    body    API的请求方法
  --mode
    required    string    body    调试模式
    - DEVELOPER 调试尚未发布的API定义
    - MARKET [调试云商店已购买的API](tag:hws)[暂未使用](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
    - CONSUMER 调试指定运行环境下的API定义
    > DEVELOPER模式，接口调用者必须是API拥有者。
    
      [MARKET模式，接口调用者必须是API购买者或拥有者。](tag:hws)
    
      CONSUMER模式，接口调用者必须有API在指定环境上的授权信息或是API拥有者。
  --path
    required    string    body    API的请求路径，需以"/"开头，最大长度1024
    > 须符合路径规范，百分号编码格式可被正确解码
  --scheme
    required    string    body    API的请求协议
    - HTTP
    - HTTPS
  --app_key
    optional    string    body    调试请求使用的APP凭据的key
  --app_secret
    optional    string    body    调试请求使用的APP凭据的密钥
  --body
    optional    string    body    请求消息体，最长2097152字节
  --domain
    optional    string    body    API的访问域名，如果使用自定义入方向端口的特性时，需要带上端口信息，用冒号分隔，例如test.com:8080。
    API的访问域名未提供时根据mode的取值使用如下默认值：
    - DEVELOPER API分组的子域名
    - MARKET [云商店为API分组分配的域名](tag:hws)[暂未使用](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
    - CONSUMER API分组的子域名
  --header.{*}.[N]
    optional    array<string>    body    头域参数，每个参数值为字符串数组，每个参数名称有如下约束：
    - 英文字母、数字、点、中连线组成
    - 必须以英文字母开头，最长32字节
    - 不支持以"X-Apig-"或"X-Sdk-"开头，不区分大小写
    - 不支持取值为"X-Stage"，不区分大小写
    - mode为MARKET或CONSUMER时，不支持取值为"X-Auth-Token"和"Authorization"，不区分大小写
    > 头域名称在使用前会被规范化，如："x-MY-hEaDer"会被规范化为"X-My-Header"
  --query.{*}.[N]
    optional    array<string>    body    查询参数，每个参数值为字符串数组，每个参数名称有如下约束：
    - 英文字母、数字、点、下划线、中连线组成
    - 必须以英文字母开头，最长32字节
    - 不支持以"X-Apig-"或"X-Sdk-"开头，不区分大小写
    - 不支持取值为"X-Stage"，不区分大小写
  --stage
    optional    string    body    调试请求指定的运行环境，仅在mode为CONSUMER时有效，未提供时有如下默认值:
    - CONSUMER RELEASE
```

## 请求示例

1. 执行 `hcloud APIG DebugApiV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG DebugApiV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_key": "value",
    "app_secret": "value",
    "body": "value",
    "domain": "value",
    "header": {
      "{*}": [
        {}
      ]
    },
    "method": "value",
    "mode": "value",
    "path": "value",
    "query": {
      "{*}": [
        {}
      ]
    },
    "scheme": "value",
    "stage": "value"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG DebugApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request
    string    调试请求报文内容
  response
    string    调试响应报文内容，响应消息体最大支持2097152字节，超过部分会被截断
    > 响应消息体超过限制长度时，超过部分会被截断，并追加"[TRUNCATED]"信息。
  latency
    integer    调试耗时，单位：毫秒
  log
    string    调试过程日志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latency": 5,
  "log": "",
  "request": "GET /test/mock HTTP/1.1\nHost: c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com\nUser-Agent: APIGatewayDebugClient/1.0\nX-Apig-Mode: debug\n\n",
  "response": "HTTP/1.1 200 OK\nTransfer-Encoding: chunked\nConnection: keep-alive\nContent-Type: application/json\nDate: Mon, 03 Aug 2020 02:51:22 GMT\nServer: api-gateway\nX-Apig-Latency: 0\nX-Apig-Ratelimit-Api: remain:99,limit:100,time:1 minute\nX-Apig-Ratelimit-Api-Allenv: remain:14999,limit:15000,time:1 second\nX-Request-Id: d4ec6e33148bdeffe8f55b43472d1251\n\nmock success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:mode. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 3a955b791bd24b1c9cd94c745f8d1aad does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
