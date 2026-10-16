# UpdateDataServiceInstanceLtsLog

开启数据服务集群LTS日志转储。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/service/instances/{{instance_id}}/lts-log-dump`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --instance_id
    required    string    path    集群ID编号。
  --log_dump
    optional    boolean    body    是否开启LTS日志转储功能，true表示开启，false表示关闭。
  --log_group_id
    optional    string    body    日志组ID。
  --log_group_name
    optional    string    body    日志组名称。
  --log_stream_id
    optional    string    body    日志流ID。
  --log_stream_name
    optional    string    body    日志流名称。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "log_dump": true,
    "log_group_id": "value",
    "log_group_name": "value",
    "log_stream_id": "value",
    "log_stream_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
