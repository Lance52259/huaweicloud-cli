# RunNerDomain

领域版本命名实体识别，对文本进行命名实体识别分析，目前支持人名、地名、组织机构、时间点、日期、百分比、货币额度、序数词、计量规格词、民族、职业、邮箱12类实体的识别。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/ner/domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分析文本，长度为1~512，文本编码为UTF-8。
  --domain
    optional    string    body    支持的领域类型，目前支持通用（general）领域、商务（business）领域、娱乐（entertainment）领域，默认为general。
  --lang
    optional    string    body    支持的文本语言类型，目前只支持中文，默认为zh。
```

## 请求示例

```bash
hcloud NLP RunNerDomain --cli-profile=profileName --project_id=value --text=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "named_entities": [
    {
      "len": 2,
      "offset": 0,
      "tag": "day",
      "word": "昨天"
    },
    {
      "len": 3,
      "offset": 2,
      "tag": "job",
      "word": "程序员"
    },
    {
      "len": 3,
      "offset": 5,
      "tag": "nr",
      "word": "李小明"
    },
    {
      "len": 2,
      "offset": 10,
      "tag": "ns",
      "word": "北京"
    },
    {
      "len": 2,
      "offset": 32,
      "tag": "ord",
      "word": "第一"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
