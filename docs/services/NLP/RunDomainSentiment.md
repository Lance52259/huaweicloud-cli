# RunDomainSentiment

领域情感分析，针对未知领域，电商，汽车领域的用户评论进行情感分析。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlu/sentiment/domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    待分析文本。文本编码要求为utf-8。仅支持中文情感分析。
    type为1（电商领域评论）时，限定200个字符以内，文本长度超过200个字符时，只检测前200个字符。
    type为2（汽车领域评论）时，限定400个字符以内，文本长度超过400个字符时，只检测前400个字符。
  --type
    optional    integer    body    取值如下：
    0：自适应领域，根据输入内容自动识别适应领域。
    1：电商领域，适用于电商领域评论。
    2：汽车领域，适用于汽车领域评论。
```

## 请求示例

```bash
hcloud NLP RunDomainSentiment --cli-profile=profileName --project_id=value --content=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "confidence": 0.96399385,
    "content": "很不错的一款车，可以改变生活方式。",
    "label": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
