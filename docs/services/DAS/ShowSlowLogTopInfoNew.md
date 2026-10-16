# ShowSlowLogTopInfoNew

获取慢日志Top用户、Top IP、Top数据库信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log/get-slow-log-top-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    query    结束时间（Unix timestamp），单位：毫秒
  --start_time
    required    integer    query    开始时间（Unix timestamp），单位：毫秒
```

## 请求示例

```bash
hcloud DAS ShowSlowLogTopInfoNew --cli-profile=profileName --project_id=value --instance_id=value --end_time=1 --start_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_user_list.[N].object_name
    string    对象名称
  top_user_list.[N].count
    integer    数量
  top_user_list.[N].percent
    number    占比
  top_user_list.[N].total
    integer    总数
  top_ip_list.[N].object_name
    string    对象名称
  top_ip_list.[N].count
    integer    数量
  top_ip_list.[N].percent
    number    占比
  top_ip_list.[N].total
    integer    总数
  top_db_list.[N].object_name
    string    对象名称
  top_db_list.[N].count
    integer    数量
  top_db_list.[N].percent
    number    占比
  top_db_list.[N].total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_db_list": [
    "string"
  ],
  "top_ip_list": [
    "string"
  ],
  "top_user_list": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
