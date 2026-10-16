# BatchCreateTags

创建/删除标签的接口，支持批量创建删除。
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/tag/v3.0/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    required    string    body    标签的执行动作，有创建或删除，创建：create，删除：delete。
  --tags.[N].key
    required    string    body    标签的键，最大长度36字符，由英文字母、数字、下划线、中划线、中文字符组成，不能以双下划线开头。
  --tags.[N].id
    optional    string    body    标签ID，保留字段，当前暂无实际作用。
  --tags.[N].value
    optional    string    body    标签的值，最大长度43字符，由英文字母、数字、下划线、点、中划线、中文字符组成，创建时必填。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS BatchCreateTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS BatchCreateTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchCreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
