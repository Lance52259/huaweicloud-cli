# RunMultiGrainedSegment

多粒度分词：给定一个句子输入，输出不同粒度的所有单词的层次结构。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/multi-grained-segment`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分词文本，长度为1~64，文本编码为UTF-8。
  --granularity
    optional    integer    body    分词粒度，1为最细粒度，2为最粗粒度，其它情况默认返回全部粒度分词树结果。
  --lang
    optional    string    body    支持的文本语言类型，目前只支持中文，默认为zh。
```

## 请求示例

```bash
hcloud NLP RunMultiGrainedSegment --cli-profile=profileName --project_id=value --text=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "content": "华为技术有限公司",
      "sub_contents": [
        {
          "content": "华为",
          "sub_contents": [
            {
              "content": "华",
              "type": "CHAR"
            },
            {
              "content": "为",
              "type": "CHAR"
            }
          ],
          "type": "WORD"
        },
        {
          "content": "技术",
          "sub_contents": [
            {
              "content": "技",
              "type": "CHAR"
            },
            {
              "content": "术",
              "type": "CHAR"
            }
          ],
          "type": "WORD"
        },
        {
          "content": "有限公司",
          "sub_contents": [
            {
              "content": "有限",
              "sub_contents": [
                {
                  "content": "有",
                  "type": "CHAR"
                },
                {
                  "content": "限",
                  "type": "CHAR"
                }
              ],
              "type": "WORD"
            },
            {
              "content": "公司",
              "sub_contents": [
                {
                  "content": "公",
                  "type": "CHAR"
                },
                {
                  "content": "司",
                  "type": "CHAR"
                }
              ],
              "type": "WORD"
            }
          ],
          "type": "WORD"
        }
      ],
      "type": "WORD"
    },
    {
      "content": "的",
      "sub_contents": [
        {
          "content": "的",
          "type": "CHAR"
        }
      ],
      "type": "WORD"
    },
    {
      "content": "总部",
      "sub_contents": [
        {
          "content": "总",
          "type": "CHAR"
        },
        {
          "content": "部",
          "type": "CHAR"
        }
      ],
      "type": "WORD"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
