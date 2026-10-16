# CreateNotificationTemplate

该接口用于新增消息通知模板。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/events/notification/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    - 新增单个企业项目下通知消息模板，填写企业项目id。
    - 不填，新增默认企业项目下通知消息模板。
  --locale
    required    string    body    消息通知模板语言。
  --name
    required    string    body    消息通知模板名称。
  --templates
    required    string    body    消息通知模板内容。
    消息通知模板内容为json字符串，具体内容是由下列参数拼接成json数组后转义而来。
    
    | 名称 |是否必选  |参数类型  |说明  |
    |--|--|--|--|
    |content  |是  |string  |消息模板内容。| 
    |subType  |是  |string  |消息模板发送类型，支持：email，sms，webhook。|
    | topic | 否 | string |邮件主题。|
    | sendType |否  |string  |当消息模板发送类型为“webhook”时需要指定消息模板格式，支持：HTML、JSON。  |
    | version |是  |string  |默认为v2。 |
  --desc
    optional    string    body    消息通知模板描述。
  --source
    optional    string    body    消息通知模板类型：
    - 不填：表示指标或事件模板
    - LTS：表示日志模板
```

## 请求示例

1. 执行 `hcloud AOM CreateNotificationTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateNotificationTemplate/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desc": "value",
    "locale": "value",
    "name": "value",
    "source": "value",
    "templates": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM CreateNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
