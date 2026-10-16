# RunEntitySentiment

实体级情感分析，本产品适用于金融方面公司实体正负面新闻的分析。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlu/entity-sentiment`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    请求文本。文本编码要求为utf-8，仅支持中文实体情感分析。
    限定content+entity长度为512以内，长度超过512时，只检测前512个字符。
  --entity
    required    string    body    请求实体。文本编码要求为utf-8.仅支持中文实体情感分析。
    限定content+entity长度为512以内，长度超过512时，只检测前512个字符。
  --type
    required    integer    body    取值如下：
    3 金融领域
```

## 请求示例

```bash
hcloud NLP RunEntitySentiment --cli-profile=profileName --project_id=value --content=value --entity=value --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "confidence": 1,
  "content": "小山金控与小马电器就提供融资事项协商一致并签署《合作框架协议》；但小克金融高管被押解回沪",
  "entity": "小克金融",
  "label": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
