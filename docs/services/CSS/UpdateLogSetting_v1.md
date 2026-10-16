# UpdateLogSetting

该接口用于修改日志基础配置。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定更改日志基础配置的集群ID。
  --agency
    optional    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  --auto_enable
    optional    boolean    body    集群日志是否开启自动备份。
  --index_prefix
    optional    string    body    设置保存日志的索引前缀。
  --keep_days
    optional    integer    body    修改日志保存的天数。
  --log_base_path
    optional    string    body    日志在OBS桶中的备份路径。
  --log_bucket
    optional    string    body    用于存储日志的OBS桶的桶名。
  --period
    optional    string    body    集群日志备份开始时间。
  --target_cluster_id
    optional    string    body    设置保存日志的目标集群ID。
```

## 请求示例

1. 执行 `hcloud CSS UpdateLogSetting/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateLogSetting/v1 --skeleton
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
  }
}
```

```bash
hcloud CSS UpdateLogSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
