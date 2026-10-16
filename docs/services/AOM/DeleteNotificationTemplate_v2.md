# DeleteNotificationTemplate

该接口用于删除消息通知模板。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/events/notification/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。
    - 删除单个企业项目下通知消息模板，填写企业项目id。
    - 不填，删除默认企业项目下通知消息模板。
  --names.[N]
    required    array<string>    body    待删除的消息通知模板名称列表。
```

## 请求示例

1. 执行 `hcloud AOM DeleteNotificationTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteNotificationTemplate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM DeleteNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
