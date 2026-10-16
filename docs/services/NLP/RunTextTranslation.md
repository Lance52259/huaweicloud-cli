# RunTextTranslation

对于用户输入原始语种的文本，转换为目标语种的文本。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/machine-translation/text-translation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    required    string    body    翻译原语言，具体取值见支持的语言列表:
    阿拉伯语	ar
    德语	de
    俄语	ru
    法语	fr
    韩语	ko
    葡萄牙语	pt
    日语	ja
    泰语	th
    土耳其语	tr
    西班牙语	es
    英语	en
    越南语	vi
    中文（简体）	zh
    中文（繁体）	zh-tw
    自动检测输入语种并翻译成目标语种，您需要指定目标语种。	auto
  --text
    required    string    body    待翻译文本，仅支持utf-8编码，长度不超过2000字符。
  --to
    required    string    body    翻译目标语言，具体取值见支持的语言列表:
    阿拉伯语	ar
    德语	de
    俄语	ru
    法语	fr
    韩语	ko
    葡萄牙语	pt
    日语	ja
    泰语	th
    土耳其语	tr
    西班牙语	es
    英语	en
    越南语	vi
    中文（简体）	zh
    中文（繁体）	zh-tw
  --scene
    optional    string    body    默认为“common”，当前只有通用场景
```

## 请求示例

1. 执行 `hcloud NLP RunTextTranslation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NLP RunTextTranslation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "from": "value",
    "scene": "value",
    "text": "value",
    "to": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud NLP RunTextTranslation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "from": "zh",
  "src_text": "欢迎使用机器翻译服务",
  "to": "en",
  "translated_text": "Welcome to use machine translation services"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
