# RunEntityLinking

针对通用领域的文本进行实体链接分析，识别出其中的实体，并返回实体相关信息。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/entity-linking`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分析文本，长度为1~50，文本编码为UTF-8。
  --lang
    optional    string    body    支持的文本语言类型，目前只支持中文，默认为zh。
```

## 请求示例

```bash
hcloud NLP RunEntityLinking --cli-profile=profileName --project_id=value --text=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entities": [
    {
      "entity_title": "李娜（流行歌手、佛门女弟子）",
      "mention": "李娜",
      "offset": 0
    },
    {
      "entity_title": "青藏高原（李娜演唱歌曲）",
      "mention": "青藏高原",
      "offset": 4
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
