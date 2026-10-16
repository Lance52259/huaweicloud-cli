# ShowJobStatus

查询实时作业的运行状态

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_name}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --job_name
    required    string    path    作业名称.
```

## 请求示例

```bash
hcloud DGC ShowJobStatus --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    作业名称。
  status
    string    作业状态：
    - STARTING：启动中
    - NORMAL：正常
    - EXCEPTION：异常
    - STOPPING： 停止中
    - STOPPED：停止
    - PAUSE: 暂停
    - ABNORMAL: 运行异常/失败
    - DISABLE: 节点禁用
    - OVERLOAD: 繁忙
    - INIT: 初始化
  starttime
    string    开始时间。
  endTime
    string    结束时间。
  lastUpdateTime
    string    状态最后更新时间。
  nodes.[N].name
    string    节点名称。
  nodes.[N].status
    string    节点状态：
    - STARTING：启动中
    - NORMAL：正常
    - EXCEPTION：异常
    - STOPPING： 停止中
    - STOPPED：停止
    - PAUSE: 暂停
    - ABNORMAL: 运行异常/失败
    - DISABLE: 节点禁用
    - OVERLOAD: 繁忙
    - INIT: 初始化
  nodes.[N].logPath
    string    节点运行日志路径
  nodes.[N].nodeType
    string    节点类型
  nodes.[N].lastInstanceStatus
    string    上一次实例的执行状态。
  nodes.[N].speed
        写入速率。
  nodes.[N].runningData
    string    节点运行时内部存放的部分数据。
  nodes.[N].totalPutBytes
        写入（输出）的总字节数。
  nodes.[N].bufferRecords
        缓冲区中的记录数。
  nodes.[N].jobInstanceId
        节点实例Id。
  nodes.[N].extendCounter
    string    扩展计数器。
  nodes.[N].totalGetBytes
        读取（输入）的总字节数 。
  nodes.[N].totalPutRecords
        写入的总记录数。
  nodes.[N].totalGetRecords
        读取的总记录数。
  createUser
    string    创建人。
  lastModifiyUser
    string    最后修改人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
