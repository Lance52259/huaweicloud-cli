# RunAspectSentiment

属性级情感分析，针对手机领域的用户评论进行属性级情感分析。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlu/aspect-sentiment`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    待分析文本。仅支持中文，文本编码要求为utf-8。 建议文本长度1000个字符以内。
  --type
    required    integer    body    取值如下：
    1 手机领域
```

## 请求示例

```bash
hcloud NLP RunAspectSentiment --cli-profile=profileName --project_id=value --content=value --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aspect_opinions": [
    {
      "aspect_category": "物流派送",
      "aspect_term": "速度",
      "confidence": 1,
      "label": 1,
      "opinion_term": "快",
      "span": [
        2,
        3,
        5,
        5
      ],
      "tag": "物流快"
    },
    {
      "aspect_category": "物流派送",
      "aspect_term": "发货",
      "confidence": 1,
      "label": 1,
      "opinion_term": "快",
      "span": [
        0,
        1,
        4,
        5
      ],
      "tag": "物流快"
    },
    {
      "aspect_category": "外形设计",
      "aspect_term": "外形",
      "confidence": 1,
      "label": 1,
      "opinion_term": "漂亮",
      "span": [
        9,
        10,
        11,
        12
      ],
      "tag": "外观大气"
    },
    {
      "aspect_category": "外形设计",
      "aspect_term": "外形",
      "confidence": 1,
      "label": 1,
      "opinion_term": "大气",
      "span": [
        9,
        10,
        14,
        15
      ],
      "tag": "外观大气"
    },
    {
      "aspect_category": "屏幕",
      "aspect_term": "屏幕",
      "confidence": 1,
      "label": 1,
      "opinion_term": "给力",
      "span": [
        20,
        21,
        22,
        23
      ],
      "tag": "屏幕高清"
    },
    {
      "aspect_category": "电池",
      "aspect_term": "快充",
      "confidence": 1,
      "label": 1,
      "opinion_term": "给力",
      "span": [
        17,
        18,
        22,
        23
      ],
      "tag": "充电快"
    }
  ],
  "confidence": 0.9234903,
  "content": "发货速度好快！手机外形漂亮又大气，快充和屏幕给力，老婆很满意！",
  "label": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
