# DeleteTracker

云审计服务目前仅支持删除已创建的数据类追踪器。删除追踪器对已有的操作记录没有影响，当您重新开通云审计服务后，依旧可以查看已有的操作记录。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/trackers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tracker_name
    optional    string    query    标识追踪器名称。
    在不传入该字段的情况下，将删除当前租户所有的数据类追踪器。
  --tracker_type
    optional    string    query    标识追踪器类型。
    默认值为"data"。传入"system"时，配合tracker_name参数可删除管理类追踪器。
```

## 请求示例

```bash
hcloud CTS DeleteTracker --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
