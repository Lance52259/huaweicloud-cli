# ListContainerImageLogs

查询容器镜像操作日志。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/image/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    integer    query    查询日志范围的最大时间
  --event_name
    optional    string    query    事件名称
  --event_type
    optional    string    query    事件类型
  --limit
    optional    integer    query    每页显示个数，默认为10
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --resource_name
    optional    string    query    资源名称
  --resource_type
    optional    string    query    资源类型
  --source_ip
    optional    string    query    触发事件的源ip
  --start_time
    optional    integer    query    查询日志范围的最小时间
  --user_name
    optional    string    query    操作用户
```

## 请求示例

1. 执行 `hcloud HSS ListContainerImageLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerImageLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "event_name": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value",
    "source_ip": "value",
    "start_time": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud HSS ListContainerImageLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    日志总条数
  data_list.[N].resource_name
    string    资源名称
  data_list.[N].resource_type
    string    资源类型
  data_list.[N].event_name
    string    事件名称
  data_list.[N].event_id
    string    事件id
  data_list.[N].event_type
    string    事件类型
  data_list.[N].source_ip
    string    触发事件的源ip
  data_list.[N].user_name
    string    触发事件的用户
  data_list.[N].time
    integer    日志产生的时间
  data_list.[N].content
    string    日志内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "content": "successfully started container k8s_infer-8995e1d2-c409-4ada-ab1b-77e611497bf1_infer-39cce5d3-8b68-4578-8e5c-77e611497bf1-1824u-role-0-6db9jrd_pool-x-infer-test-04f258c84780d5a52f3bc00dc15aa5e7_ac085160-d5a5-4251-ab06-30e6c33dedc4_0",
      "event_id": "f989**25-b3a4-4d88-b05a-cc***cd1205",
      "event_name": "operation",
      "event_type": "eventtype",
      "resource_name": "name",
      "resource_type": "scc_hss_container/hello-world:*",
      "source_ip": "100.93.10.***",
      "time": 1737465650731,
      "user_name": "usertest"
    }
  ],
  "total_num": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
