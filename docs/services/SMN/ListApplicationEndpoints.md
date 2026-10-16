# ListApplicationEndpoints

查询平台的endpoint列表。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/applications/{{application_urn}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_urn
    required    string    path    Application的唯一资源标识，可通过[查询Application](smn_api_57004.xml)获取该标识。
  --enabled
    optional    string    query    设备是否可用，值为true或false字符串。
  --limit
    optional    integer    query    查询的数量限制。
    
    取值范围：1~100，取值一般为10，20，50。功能说明：每页返回的资源个数。默认值为100。
  --offset
    optional    integer    query    偏移量。
    
    偏移量为一个大于0小于资源总个数的整数，表示查询该偏移量后面的所有的资源，默认值为0。
  --token
    optional    string    query    设备token，最大长度512个字节。
  --user_data
    optional    string    query    用户数据，最大长度2048个字节。
```

## 请求示例

1. 执行 `hcloud SMN ListApplicationEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN ListApplicationEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_urn": "value",
    "project_id": "value"
  },
  "query": {
    "enabled": "value",
    "limit": 1,
    "offset": 1,
    "token": "value",
    "user_data": "value"
  }
}
```

```bash
hcloud SMN ListApplicationEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  next_page_flag
    boolean    是否有下一页标识。
  endpoints.[N].create_time
    string    创建application的时间 时间格式为UTC时间，YYYY-MM-DDTHH:MM:SSZ。
  endpoints.[N].endpoint_urn
    string    Application endpoint的唯一资源标识。
  endpoints.[N].user_data
    string    用户自定义数据 最大长度支持UTF-8编码后2048字节。
  endpoints.[N].enabled
    string    endpoint启用开关 true或false字符串。
  endpoints.[N].token
    string    设备token 最大长度512个字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "create_time": "2018-01-12T01:25:14Z",
      "enabled": "true",
      "endpoint_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:endpoint-APNS-application_name-62f0bafec61c45fbbb5d0fc6bd696a2d",
      "token": "1f2fda4c1013c47ac4c59bd22379d88e14b07b0ebf47f2f79d1a6b06ed03390d",
      "user_data": "no user data"
    }
  ],
  "next_page_flag": false,
  "request_id": "c90d871f77f7425cae0a8b772a563d17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
