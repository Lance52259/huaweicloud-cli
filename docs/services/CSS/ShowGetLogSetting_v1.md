# ShowGetLogSetting

该接口用于日志基础配置查询。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
```

## 请求示例

```bash
hcloud CSS ShowGetLogSetting/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logConfiguration.id
    string    日志备份ID，通过系统UUID生成。
  logConfiguration.clusterId
    string    集群ID。
  logConfiguration.obsBucket
    string    用于存储日志的OBS桶的桶名。
  logConfiguration.agency
    string    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  logConfiguration.updateAt
    integer    更新时间。格式为：Unix时间戳格式。
  logConfiguration.basePath
    string    日志在OBS桶中的备份路径。
  logConfiguration.autoEnable
    boolean    自动备份开关。
    - true: 自动备份开启。
    - false: 自动备份关闭。
  logConfiguration.period
    string    自动备份日志开始时间。当autoEnable为false时该字段为null。格式为：格林威治标准时间。
  logConfiguration.logSwitch
    boolean    日志开关。
    - true: 日志开启。
    - false: 日志关闭。
  realTimeLogCollectRecord.id
    string    日志采集ID，通过系统UUID生成。
  realTimeLogCollectRecord.clusterId
    string    集群ID。
  realTimeLogCollectRecord.indexPrefix
    string    日志保存索引的前缀。
  realTimeLogCollectRecord.keepDays
    integer    日志保存时间。
  realTimeLogCollectRecord.targetClusterId
    string    保存日志的目标集群ID。
  realTimeLogCollectRecord.status
    string    日志实时采集任务状态。
  realTimeLogCollectRecord.createAt
    integer    日志实时采集任务开启时间。
  realTimeLogCollectRecord.updateAt
    integer    日志实时采集任务更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logConfiguration": {
    "agency": "css_obs_agency",
    "autoEnable": false,
    "basePath": "css/log",
    "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
    "id": "d455a541-597e-4846-a6be-baad0ea361b1",
    "logSwitch": true,
    "obsBucket": "css-auto-test",
    "period": "00:00 GMT+08:00",
    "updateAt": 1633663681055
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
