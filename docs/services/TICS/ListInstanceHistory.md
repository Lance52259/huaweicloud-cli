# ListInstanceHistory

查询作业的历史实例列表

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/job-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
  --job_id
    optional    string    query    任务id，最大32位，字母和数字组成
```

## 请求示例

1. 执行 `hcloud TICS ListInstanceHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TICS ListInstanceHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "league_id": "value",
    "project_id": "value"
  },
  "query": {
    "job_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud TICS ListInstanceHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "end_time": "2022-10-28T03:34:35.000+00:00",
      "id": "f9533bfefca7467e88feca4f592c3b04",
      "job_instance_type": "SQL",
      "job_name": "F3jDA",
      "result_ext": "1",
      "round_id": 1,
      "start_time": "2022-10-28T03:34:28.000+00:00",
      "status": "SUCCEEDED"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
