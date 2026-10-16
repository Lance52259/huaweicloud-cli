# ListFlows

获取流列表

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/flows`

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
  --limit
    optional    integer    query    每页记录数
    
    取值范围[1,100]
    
    默认值：10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
```

## 请求示例

1. 执行 `hcloud Live ListFlows/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListFlows/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Live ListFlows/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  flows.[N].name
    string    流名称
  flows.[N].region
    string    区域
  flows.[N].flow_id
    string    流id
  flows.[N].status
    string    当前状态，ACTIVE运行中，STANDBY未启动
  flows.[N].description
    string    描述
  flows.[N].protocol
    string    协议，srt-caller，srt-listener
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flows": [
    {
      "description": "test",
      "flow_id": "fcbc63d1-06d8-47ba-8fd9-cd0096b72f6d",
      "name": "test",
      "protocol": "srt-caller",
      "region": "cn-north-5",
      "status": "STANDBY"
    }
  ],
  "total": 8
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request parameters is invalid"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
