# ListAuditOperateLogsNew

查询用户操作日志信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/operation-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --page
    required    string    body    页数
  --size
    required    string    body    每页条数
  --action
    optional    string    body    动作名称
    - CREATE：创建
    - DELETE：删除
    - DOWNLOAD：下载
    - UPDATE：更新
  --result
    optional    string    body    执行结果
    - success：成功
    - fail：失败
  --time.end_time
    optional    string    body    开始时间，必须和end_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.start_time
    optional    string    body    结束时间，必须和start_time成对出现。格式必须为yyyy-MM-dd HH:mm:ss。UTC时间
  --time.time_range
    optional    string    body    请求查询的时间段，和start_time，end_time不能同时使用，同时传该参数优先级更高。
    - HALF_HOUR：半小时
    - HOUR：1小时
    - THREE_HOUR：3小时
    - TWELVE_HOUR：12小时
    - DAY：1天
    - WEEK：1周
    - MONTH：一个月
  --user_name
    optional    string    body    操作日志用户名
```

## 请求示例

1. 执行 `hcloud DBSS ListAuditOperateLogsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditOperateLogsNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "page": "value",
    "result": "value",
    "size": "value",
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    },
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ListAuditOperateLogsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  operate_log.[N].id
    string    操作日志ID
  operate_log.[N].user
    string    操作日志用户名
  operate_log.[N].time
    string    该条记录发生的时间，格式为时间戳。
  operate_log.[N].action
    string    该条记录的操作类型
    - create：创建
    - update：更新
    - delete：删除
    - download：下载
  operate_log.[N].function
    string    该条记录的功能类型
  operate_log.[N].name
    string    该条记录对应的用户操作对象
  operate_log.[N].description
    string    该条记录具体的描述
  operate_log.[N].result
    string    该条记录对应用户执行的结果
    - success：成功
    - fail：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate_log": [
    {
      "action": "删除",
      "description": "删除审计的数据库",
      "function": "数据库列表",
      "id": "1LJP-HgBCwCqSg3BVuAp",
      "name": "db01 ",
      "result": "success",
      "time": "2021-04-22 06:40:52",
      "user": "hby-test"
    },
    {
      "action": "更新",
      "description": "关闭审计客户端",
      "function": "数据库列表",
      "id": "07JO-HgBCwCqSg3ByOAD",
      "name": "db01 ",
      "result": "success",
      "time": "2021-04-22 06:40:15",
      "user": "hby-test"
    },
    {
      "action": "创建",
      "description": "创建新的数据库",
      "function": "数据库列表",
      "id": "ULKM93gBCwCqSg3BZeD1",
      "name": "db01",
      "result": "success",
      "time": "2021-04-22 03:07:56",
      "user": "hby-test"
    }
  ],
  "total_num": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
