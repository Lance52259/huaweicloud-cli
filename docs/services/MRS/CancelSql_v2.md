# CancelSql

在MRS集群中取消一条SQL的执行任务。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/sql-execution/{{sql_id}}/cancel`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --sql_id
    required    string    path    SQL的执行ID，即提交SQL语句返回结果中的sql_id。
```

## 请求示例

```bash
hcloud MRS CancelSql/v2 --cli-profile=profileName --project_id=value --cluster_id=value --sql_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    错误信息。
  status
    string    取消SQL的执行结果。
    说明：
    默认返回SUCCEED，对于已经结束的任务也会返回SUCCEED，只有取消正在运行的SQL时没成功才会FAILED。
    枚举值：
    - SUCCEED：成功
    - FAILED：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "SUCCEED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": "Cancel sql error",
  "status": "FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
