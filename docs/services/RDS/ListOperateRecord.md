# ListOperateRecord

查询指定实例的操作记录

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/operate-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --end_time
    required    integer    body    查询结束时间，格式为毫秒级时间戳。
  --start_time
    required    integer    body    查询开始时间，格式为毫秒级时间戳。
  --level
    optional    string    body    事件等级
  --limit
    optional    string    body    查询数量，默认为10。
  --offset
    optional    string    body    查询偏移量，默认为0。
  --operate_type
    optional    string    body    操作类型
  --order
    optional    string    body    排序方式，默认为desc（倒序）。取值范围：desc（倒序）、asc（正序）。
  --sort
    optional    string    body    排序字段，默认为operate_time。取值范围：operate_type、user_name、operate_time、level。
  --user_name
    optional    string    body    用户名称
```

## 请求示例

1. 执行 `hcloud RDS ListOperateRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListOperateRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": 1,
    "level": "value",
    "limit": "value",
    "offset": "value",
    "operate_type": "value",
    "order": "value",
    "sort": "value",
    "start_time": 1,
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListOperateRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  all_operate_type
    array    所有事件类型
  count
    integer    本次查询事件列表返回的事件记录的总条数
  traces
    array    本次查询事件列表返回的事件记录
  traces.level
    string    事件等级
  traces.operate_time
    integer    操作时间
  traces.operate_type
    string    操作类型
  traces.user_name
    string    用户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_operate_type": [
    "string"
  ],
  "count": 0,
  "traces": [
    {
      "level": "string",
      "operate_time": 0,
      "operate_type": "string",
      "user_name": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
