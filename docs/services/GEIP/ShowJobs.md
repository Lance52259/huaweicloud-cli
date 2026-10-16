# ShowJobs

查询Job详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/jobs/{{job_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --job_id
    required    string    path    job_id
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ShowJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "job_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ShowJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "action": "CreateGEIPGraph",
    "end_time": "2023-12-12T07:37:36Z",
    "error_code": null,
    "error_message": null,
    "error_task": null,
    "id": "1318b3c3-75a1-46e7-845f-0562d07de7e0",
    "start_time": "2023-12-12T07:37:36Z",
    "status": "FINISH_SUCC"
  },
  "request_id": "ce9c7dfb77ee01f7987a86030650be4f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
