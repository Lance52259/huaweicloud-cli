# RunTextSimilarity

文本相似度服务，对文本对进行相似度计算。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/text-similarity`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text1
    required    string    body    待计算文本1，中文长度1~512，英文长度1~2000，文本编码为UTF-8。
  --text2
    required    string    body    待计算文本2，中文长度1~512，英文长度1~2000，文本编码为UTF-8。
  --lang
    optional    string    body    支持的文本语言类型，目前支持中文（zh）和英文（en），默认为中文。
```

## 请求示例

```bash
hcloud NLP RunTextSimilarity --cli-profile=profileName --project_id=value --text1=value --text2=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "similarity": 0.785876
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
