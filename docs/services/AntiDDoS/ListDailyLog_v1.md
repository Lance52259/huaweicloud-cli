# ListDailyLog

查询指定EIP在过去24小时之内的异常事件信息，异常事件包括清洗事件和黑洞事件，查询延迟在5分钟之内。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --floating_ip_id
    required    string    path    用户EIP对应的ID
  --ip
    optional    string    query    用户EIP
  --limit
    optional    string    query    返回结果个数限制，此次查询返回数量最大值，取值范围：1～100，与offset配合使用。
    若“limit”与“offset”均不携带则返回所有主机列表。
  --offset
    optional    string    query    偏移量，“limit”携带时此字段有效。
  --sort_dir
    optional    string    query    可选范围：
    - desc：表示时间降序
    - asc：表示时间升序
    默认值为“desc”。
```

## 请求示例

1. 执行 `hcloud AntiDDoS ListDailyLog/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AntiDDoS ListDailyLog/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "floating_ip_id": "value",
    "project_id": "value"
  },
  "query": {
    "ip": "value",
    "limit": "value",
    "offset": "value",
    "sort_dir": "value"
  }
}
```

```bash
hcloud AntiDDoS ListDailyLog/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    弹性IP总数
  logs.[N].start_time
    integer    开始时间
  logs.[N].end_time
    integer    结束时间
  logs.[N].status
    integer    防护状态，可选范围：
    - 1：表示清洗
    - 2：表示黑洞
  logs.[N].trigger_bps
    integer    触发时流量
  logs.[N].trigger_pps
    integer    触发时报文速率
  logs.[N].trigger_http_pps
    integer    触发时HTTP请求速率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
