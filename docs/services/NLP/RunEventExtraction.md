# RunEventExtraction

事件抽取是指从自然语言文本中抽取指定类型的事件以及相关实体信息，并形成结构化数据输出的文本处理技术。
目前只支持金融公告中会议召开、聘任、辞职、股票增持、股票减持5类事件以及相关要素的抽取。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/event-extraction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分析文本，长度为1~256，文本编码为UTF-8。
```

## 请求示例

```bash
hcloud NLP RunEventExtraction --cli-profile=profileName --project_id=value --text=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "events": [
    {
      "argument": [
        {
          "role": "Sub",
          "span": [
            16,
            28
          ],
          "word": "云南小一企业管理有限公司"
        },
        {
          "role": "Time-Ending",
          "span": [
            49,
            69
          ],
          "word": "2020年2月21日至2020年5月8日"
        },
        {
          "role": "Decreasing-Num",
          "span": [
            105,
            112
          ],
          "word": "449,949"
        },
        {
          "role": "Decreasing-Rate",
          "span": [
            127,
            134
          ],
          "word": "1.0124%"
        },
        {
          "role": "After-Num",
          "span": [
            144,
            153
          ],
          "word": "6,778,351"
        },
        {
          "role": "After-Rate",
          "span": [
            161,
            167
          ],
          "word": "15.25%"
        }
      ],
      "event_trigger": "减持",
      "event_type": "股票减持",
      "trigger_span": [
        34,
        36
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
