# ListLivePlatforms

该接口用于查询直播平台列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/live-platforms/platforms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --access_type
    optional    string    query    平台对接类型。|
    * MEITUAN_OFFICIAL：对接美团直播平台官方接口
    * MSS_STANDARD：对接MetaStudio定义的标准接口
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListLivePlatforms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListLivePlatforms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio ListLivePlatforms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  live_platforms.[N].platform_id
    string    平台ID
  live_platforms.[N].access_type
    string    平台对接类型。
    * MEITUAN_OFFICIAL：对接美团直播平台官方接口
    * MSS_STANDARD：对接MetaStudio定义的标准接口
  live_platforms.[N].name
    string    直播平台名称
  live_platforms.[N].authorization_info.authorize_state
    string    授权状态。
    * AUTHORIZED: 已授权
    * UNAUTHORIZED: 未授权
  live_platforms.[N].authorization_info.authorized_time
    string    授权时间
  live_platforms.[N].authorization_info.expire_time
    string    过期时间
  live_platforms.[N].authorization_info.account
    string    授权账号信息。
    美团平台对应：opBizCode
  live_platforms.[N].auth_config.key
    string    密钥Key。调用自定义直播平台时使用。
    使用方式：
    调用接口时，增加两个头域：x-hw-mss-time，x-hw-mss-secret
    * x-hw-mss-time：当前时间戳。Unix时间戳的十六进制结果。1分钟内有效。
    
    
    示例： 66df9308（即2024.09.10 08:30:00）
    * x-hw-mss-secret：鉴权串。hmac_sha256(Key, URI（product_query_url,query参数按照Key的字典序排列）+ x-hw-mss-time)
    
    示例：
    URL  https://api.example.com/v1/products?live_id=111&limit=10&offset=0
    
    
    Key：GCTbw44s6MPLh4GqgDpnfuFHgy25Enly
    
    
    hwTime：66df9308
    
    
    x-hw-mss-secret=hmac_sha256(GCTbw44s6MPLh4GqgDpnfuFHgy25Enly,api.example.com/v1/products?limit=10&live_id=111&offset=066df9308)=5e7fe8869a12a87ea966d9edbc02e38cd4ce62c73b8b05c638f15835e78902d7
    
    
    x-hw-mss-secret: 5e7fe8869a12a87ea966d9edbc02e38cd4ce62c73b8b05c638f15835e78902d7
  live_platforms.[N].callback_config.[N].api_type
    string    API类型。
    * PRODUCT_QUERY: 查询商品
    * LIVE_EVENT_CALLBACK: 直播事件回调
  live_platforms.[N].callback_config.[N].url
    string    URL。仅支持HTTPS形式URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "live_platforms": [
    {
      "name": "meituan"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
