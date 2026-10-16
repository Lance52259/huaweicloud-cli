# ListTakeOverTask

查询OBS存量托管任务列表。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/obs/host/stock/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --page
    optional    integer    query    分页编号，默认为0。
  --size
    optional    integer    query    每页记录数。
    
    默认10，范围[1,100]，指定task_id时该参数无效。
  --status
    optional    string    query    任务状态。
  --task_id
    optional    string    query    任务ID。
```

## 请求示例

1. 执行 `hcloud VOD ListTakeOverTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListTakeOverTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ListTakeOverTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].bucket
    string    桶名。
  tasks.[N].object
    string    目录/文件名。
  tasks.[N].host_type
    integer    托管类型。
    
    取值如下：
    - 0：表示存储到点播桶
    - 1：表示存储在租户桶
    - 2：表示存储到租户OBS桶中，且输出目录与源文件的存储目录相同。
  tasks.[N].output_bucket
    string    输出桶 。
  tasks.[N].output_path
    string    输出路径 。
  tasks.[N].task_id
    string    任务ID。
  tasks.[N].suffix.[N]
    array<string>    托管文件类型。
  tasks.[N].template_group_name
    string    转码模板组 。
  tasks.[N].create_time
    string    创建时间。
  tasks.[N].end_time
    string    结束时间。
  tasks.[N].status
    string    任务状态。
  tasks.[N].exec_desc
    string    媒资的任务执行描述汇总。
  total
    integer    任务数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "20210629074248",
  "end_time": "20210629074250",
  "exec_desc": null,
  "host_type": 0,
  "object": "play_violin.mp4",
  "output_bucket": "",
  "output_path": null,
  "status": "SUCCEED",
  "suffix": [],
  "task_id": "973",
  "tasks": [
    {
      "bucket": "obs-test"
    }
  ],
  "template_group_name": null,
  "total": 1
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
