# ListSpecIssueStayTimes

获取指定工作项停留时间

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/issues/duration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --issue_ids.[N]
    optional    array<string>    body    工作项id字符串
  --project_id
    optional    string    body    项目uuid
```

## 请求示例

1. 执行 `hcloud ProjectMan ListSpecIssueStayTimes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListSpecIssueStayTimes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "issue_ids": [
      {}
    ],
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan ListSpecIssueStayTimes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fails.[N]
    array<string>    工作项id字符串
  data.[N].id
    string    工作项id字符串
  data.[N].stay_time
    integer    停留时间（单位：秒）
  total_stay_time
    integer    停留时间求和（单位：秒）
  total
    integer    停留时间求和的工作项个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"fails\": [\n\t\t\"1212123\"\n\t],\n\t\"data\": [\n\t\t{\n\t\t\t\"id\": \"6330741\",\n\t\t\t\"stay_time\": 1238172\n\t\t}\n\t],\n\t\"total_stay_time\": 1238172,\n\t\"total\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
