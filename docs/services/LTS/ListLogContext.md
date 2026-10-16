# ListLogContext

查询上下文日志 该接口用于查询指定日志前（上文）后（下文）的若干条日志。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups/{{log_group_id}}/streams/{{log_stream_id}}/context`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    日志组ID，获取方式请参见：[获取项目ID，获取账号ID，日志组ID、日志流ID](lts_api_0006.xml)
  --log_stream_id
    required    string    path    日志流ID，获取方式请参见：[获取项目ID，获取账号ID，日志组ID、日志流ID](lts_api_0006.xml)
  --__time__
    optional    string    body    自定义时间特性时间字段，字段值需要从日志结果中获取，毫秒级时间戳。若已开启云端结构化自定义时间功能，需要使用该字段和line_num字段共同进行上下文查询。
  --backwards_size
    optional    integer    body    指定起始日志往前（上文）的日志条数，取值范围 [0, 500] ，默认值100
  --forwards_size
    optional    integer    body    指定起始日志往后（下文）的日志条数，取值范围 [0, 500] ，默认值100
  --line_num
    optional    string    body    日志单行序列号，字段值需要从日志结果中获取，纳秒级时间戳。
  --scroll_id
    optional    string    body    分页查询时，若上次查询的返回结果中包含该字段，需要增加该字段参与分页查询。
```

## 请求示例

1. 执行 `hcloud LTS ListLogContext --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListLogContext --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "__time__": "value",
    "backwards_size": 1,
    "forwards_size": 1,
    "line_num": "value",
    "scroll_id": "value"
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListLogContext --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backwards_count": 1,
  "forwards_count": 2,
  "logs": [
    {
      "content": "2024-09-01/09:30:00 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154215000000000"
    },
    {
      "content": "2024-09-01/09:30:01 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154216000000000"
    },
    {
      "content": "2024-09-01/09:30:02 this log is Error NO 1",
      "labels": {
        "appName": "default_appname",
        "category": "LTS",
        "clusterId": "CONFIG_FILE",
        "clusterName": "CONFIG_FILE",
        "containerName": "CONFIG_FILE",
        "nameSpace": "CONFIG_FILE",
        "podName": "default_procname"
      },
      "line_num": "1725154217000000000"
    }
  ],
  "total_count": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "Invalid projectId"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
