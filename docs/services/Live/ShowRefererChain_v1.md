# ShowRefererChain

查询Referer防盗链黑白名单

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/guard/referer-chain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    query    直播播放域名
```

## 请求示例

1. 执行 `hcloud Live ShowRefererChain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowRefererChain/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live ShowRefererChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    直播域名
  guard_switch
    string    referer防盗链开关：true表示开启；false表示关闭
  referer_config_empty
    string    是否包含referer头域：true表示包含；false表示不包含；guard_switch为true则必填
  referer_white_list
    string    是否为referer白名单：true表示白名单；false表示黑名单；guard_switch为true则必填
  referer_auth_list.[N]
    array<string>    域名列表，域名为正则表达式；最多支持配置100个域名，以英文“;”进行分隔；guard_switch为true则必填
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": "play.example.com",
  "guard_switch": "true",
  "referer_auth_list": [
    "^http://test.*com$",
    "abc.com"
  ],
  "referer_config_empty": "true",
  "referer_white_list": "false"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
