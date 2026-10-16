# SaveLtsConfigs

- 将实例日志与LTS日志流关联，后台将自动上传实例日志到关联的LTS日志流里。
- 关联成功后，会产生一定费用，具体计费可参考云日志服务（LTS）的定价详情。
- 系统会为当前选择的日志流创建对应日志类型的结构化配置，若该日志流已存在其他日志类型的结构化配置，系统会进行覆盖。


- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_ids.[N]
    required    array<string>    body    需要建立关联的实例ID列表。
  --log_type
    required    string    body    日志类型。slow_log表示慢日志。
  --lts_group_id
    required    string    body    LTS日志组ID。可通过云日志服务-“查询账号下所有日志组”API接口获取。
  --lts_stream_id
    required    string    body    LTS日志流ID。可通过云日志服务-“查询指定日志组下的所有日志流”API接口获取。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL SaveLtsConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL SaveLtsConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "log_type": "value",
    "lts_group_id": "value",
    "lts_stream_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL SaveLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
