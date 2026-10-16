# ShowHistorySessionAnalyseDownloadInfo

查询历史会话分析的下载信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/history-session-analyse-upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --type
    required    string    query    类型。
    session    表示下载历史会话
    wait_event    表示下载历史等待事件
    top_sql    表示下载历史top sql
```

## 请求示例

```bash
hcloud RDS ShowHistorySessionAnalyseDownloadInfo --cli-profile=profileName --project_id=value --instance_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "list": [
    {
      "end_time": 1765249216000,
      "file_link": "xxx",
      "file_link_expiration_time": 1765281653734,
      "file_name": "a8e531baf4804b0a840e1b98cd146caf_topSql_download_1_20251209115539926.zip",
      "file_size": "225.0",
      "start_time": 1764869600000,
      "status": "SUCCESS",
      "workflow_id": "705bbb2d-b568-42ee-8ad7-f9b43f6780f1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
