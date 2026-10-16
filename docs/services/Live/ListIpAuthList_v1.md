# ListIpAuthList

查询推流/播放域名的IP黑/白名单。
- 黑名单模式：禁止指定的IP或网段
- 白名单模式：仅允许指定的IP或网段
- 默认：全放通。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/guard/ip`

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
    required    string    query    推流域名或播放域名
```

## 请求示例

1. 执行 `hcloud Live ListIpAuthList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListIpAuthList/v1 --skeleton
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
hcloud Live ListIpAuthList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    推流域名或播放域名
  auth_type
    string    鉴权类型。
    包含如下取值：
    - WHITE：IP白名单鉴权。
    - BLACK：IP黑名单鉴权。
    - NONE：不鉴权。
  ip_auth_list
    string    IP黑名单列表，IP之间用;分隔，如192.168.0.0;192.168.0.8，最多支持配置100个IP。支持IP网段添加，例如127.0.0.1/24表示采用子网掩码中的前24位为有效位，即用32-24=8bit来表示主机号，该子网可以容纳2^8 - 2 = 254 台主机。故127.0.0.1/24 表示IP网段范围是：127.0.0.1~127.0.0.255
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": "WHITE",
  "domain": "play.example.huawei.com",
  "ip_auth_list": "192.168.0.0;192.168.0.8"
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
