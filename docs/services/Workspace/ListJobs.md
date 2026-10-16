# ListJobs

查询应用安装job信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/app-center/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    query    应用ID。
  --instance_id
    optional    string    query    实例ID。
  --job_status
    optional    string    query    任务状态：
    * `INIT` - 初始化中
    * `WAITING` - 等待安装结束
    * `SUCCESS` - 成功
    * `FAIL` - 失败任务状态
  --limit
    optional    integer    query    单次查询的大小[1-100]，默认值10。
  --offset
    optional    integer    query    查询的偏移量，默认值0。
  --target
    optional    string    query    安装实例的用户。
```

## 请求示例

1. 执行 `hcloud Workspace ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "instance_id": "value",
    "job_status": "value",
    "limit": 1,
    "offset": 1,
    "target": "value"
  }
}
```

```bash
hcloud Workspace ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    任务ID。
  items.[N].app_id
    string    应用ID。
  items.[N].app_name
    string    应用名称。
  items.[N].app_version
    string    应用版本。
  items.[N].instance_id
    string    实例ID(桌面或者云应用实例的资源ID)。
  items.[N].instance_sid
    string    实例的sid。
  items.[N].instance_name
    string    实例名称。
  items.[N].operator
    string    操作用户。
  items.[N].target
    string    目标用户。
  items.[N].job_status
    string    实例类型：
    * `INIT` - 初始化中
    * `WAITING` - 等待安装结束
    * `SUCCESS` - 成功
    * `FAIL` - 失败
  items.[N].error_message
    string    任务失败时的原因。
  items.[N].create_time
    string    创建时间。
  items.[N].update_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {
      "app_id": "xxxx-xxx-xxx-xxx",
      "app_name": "Workspace.exe",
      "app_version": "v1.1.1",
      "create_time": "2022-03-07T10:40:43.858Z",
      "error_message": "",
      "id": "xxxxx-xxx-xx",
      "instance_id": "xxx-xxxx-xxxx",
      "instance_name": "APS-XXXXXX",
      "instance_sid": "xxxx-xxx-xxxx",
      "job_status": "INIT",
      "operator": "zhangsan**@huawei.com",
      "target": "lisi**@huawei.com",
      "update_time": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
