# GetPluginDetails

该接口展示该集群对自定义插件的造作列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /rest/usearch/v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterId
    required    string    path    指定待操作的集群ID。
  --projectId
    required    string    path    项目ID。获取方法请参见[获取项目ID和名称](css_03_0071.xml)。
```

## 请求示例

```bash
hcloud CSS GetPluginDetails/v1 --cli-profile=profileName --clusterId=value --projectId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].createAt
    number    操作创建（执行）时间，毫秒例如 1689819841000。
  results.[N].failedMsg
    string    操作失败原因。
  results.[N].finishedAt
    number    操作结束（执行结束）时间，毫秒例如 1689819908000。
  results.[N].jobStatus
    string    造作任务执行状态。如SUCCESS。
  results.[N].jobType
    string    该操作执行任务类型。 如jobType。
  results.[N].pluginName
    string    操作任务执行对象名称。如：discovery-azure-classic-7.9.3.zip。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
