# DeleteClickHouseDataBaseReplication

删除数据同步。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --database_name
    required    string    path    数据库名。
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB DeleteClickHouseDataBaseReplication --cli-profile=profileName --project_id=value --database_name=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "18ef8ee3-b880-4851-8978-bb6acbd4e695"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
