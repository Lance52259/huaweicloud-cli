# ListGeoBlockingConfig

查询播放域名的地域限制列表。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain/geo-blocking`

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
  --play_domain
    required    string    query    播放域名
```

## 请求示例

1. 执行 `hcloud Live ListGeoBlockingConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListGeoBlockingConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "play_domain": "value"
  }
}
```

```bash
hcloud Live ListGeoBlockingConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  play_domain
    string    直播播放域名
  apps.[N].app
    string    应用名
  apps.[N].area_whitelist.[N]
    array<string>    限制区域列表, 空列表表示不限制。
    除中国以外，其他地区代码，2位字母大写。代码格式参阅[ISO 3166-1
    alpha-2](https://www.iso.org/obp/ui/#search/code/)
    包含如下部分取值：
    - CN-IN：中国大陆
    - CN-HK：中国香港
    - CN-MO：中国澳门
    - CN-TW：中国台湾
    - BR：巴西
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "app": "live",
      "area_whitelist": [
        "CN-IN",
        "CN-HK",
        "CN-MO",
        "CN-TW",
        "BR"
      ]
    }
  ],
  "play_domain": "play.example.huawei.com"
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
