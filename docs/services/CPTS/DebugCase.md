# DebugCase

调试用例

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/test-suites/{{test_suite_id}}/tasks/{{task_id}}/cases/{{case_id}}/debug`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_id
    required    integer    path    用例id
  --task_id
    required    integer    path    任务id
  --test_suite_id
    required    integer    path    测试工程id
  --cluster_id
    required    integer    body    资源组id
  --cluster_type
    required    string    body    资源组类型（共享资源组：shared-cluster-internet；私有资源组：private-cluster）
  --status
    required    integer    body    状态（9：启动调试）
  --without_package
    required    integer    body    套餐包VUM不足的情况下用户选择是不是要走按需计费模式（当前版本固定值：0）
  --type
    optional    integer    body    类型（0：事务（默认）；1：用例）
```

## 请求示例

1. 执行 `hcloud CPTS DebugCase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS DebugCase --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "status": 1,
    "type": 1,
    "without_package": 1
  },
  "path": {
    "case_id": 1,
    "project_id": "value",
    "task_id": 1,
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS DebugCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  extend
    string    扩展信息
  result.[N].body
    string    响应内容
  result.[N].errorReason
    string    错误原因
  result.[N].header.Connection
    string    连接
  result.[N].header.Content-Type
    string    内容类型
  result.[N].header.Host
    string    主机
  result.[N].name
    string    请求名称
  result.[N].responseTime
    integer    响应时间
  result.[N].result
    integer    调试结果（1：成功；）
  result.[N].returnBody
    string    响应正文
  result.[N].returnHeader.Connection
    string    连接
  result.[N].returnHeader.Content-Length
    string    内容长度
  result.[N].returnHeader.Content-Type
    string    内容类型
  result.[N].returnHeader.Date
    string    时间
  result.[N].returnHeader.Vary
    string    兼容性保留，当前版本未使用
  result.[N].statusCode
    string    响应状态码
  result.[N].url
    string    请求地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": [
    {
      "body": "",
      "errorReason": "",
      "header": {
        "Content-Type": "application/json",
        "Host": "100.93.1.72:8443"
      },
      "name": "Msg-84012",
      "responseTime": 24,
      "result": 1,
      "returnBody": "",
      "returnHeader": {
        "Content-Length": "0",
        "Content-Type": "text/plain; charset=utf-8",
        "Date": "Mon, 19 Sep 2022 07:29:46 GMT"
      },
      "statusCode": "200 OK",
      "url": "GET https://100.93.1.72:8443/goserver/reflect"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
