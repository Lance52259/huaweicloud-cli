# StartLogs

该接口用于开启集群的日志备份或日志采集功能开关。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定开启日志的集群ID。
  --action
    optional    string    query    action支持base_log_collect和real_time_log_collect两种，base就是之前历史的能力，real_time为实时采集能力，默认不传就是base，兼容之前的逻辑
  --agency
    optional    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  --auto_enable
    optional    boolean    body    集群日志是否开启自动备份。
  --index_prefix
    optional    string    body    保存日志的索引前缀。action等于real_time_log_collect时必选
  --keep_days
    optional    integer    body    日志保存时间。action等于real_time_log_collect时必选
  --log_base_path
    optional    string    body    日志在OBS桶中的备份路径。
  --log_bucket
    optional    string    body    用于存储日志的OBS桶的桶名。
  --period
    optional    string    body    集群日志备份开始时间。
  --target_cluster_id
    optional    string    body    保存日志的目标集群。action等于real_time_log_collect时必选
```

## 请求示例

1. 执行 `hcloud CSS StartLogs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS StartLogs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": "value",
    "auto_enable": true,
    "index_prefix": "value",
    "keep_days": 1,
    "log_base_path": "value",
    "log_bucket": "value",
    "period": "value",
    "target_cluster_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud CSS StartLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
