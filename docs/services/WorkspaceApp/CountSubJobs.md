# CountSubJobs

该接口用于查询异步子任务数量。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-sub-jobs/actions/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    optional    string    query    任务ID。
  --job_type
    optional    string    query    任务类型，传入多个任务类型的时候将任务类型用英文逗号(,)进行分隔：
    - CREATE_SERVER 创建服务器
    - CREATE_SERVER_IMAGE 创建镜像
    - DELETE_SERVER 删除服务器
    - UPGRADE_ACCESS_AGENT 升级access agent
  --status
    optional    string    query    job详情的状态：
    * `WAITING` - 等待
    * `RUNNING` - 运行中
    * `SUCCESS` - 成功
    * `FAILED` - 失败
    * `ABNORMAL` - 异常
    * `ROLLBACK` - 回滚中
    * `ABORTING` - 取消
```

## 请求示例

```bash
hcloud WorkspaceApp CountSubJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
