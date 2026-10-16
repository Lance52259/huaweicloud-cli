# RunDependencyParser

识别句子中词汇与词汇之间的相互依存关系。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/dependency-parser`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分析文本，长度为1~32，文本编码为utf-8。
  --lang
    optional    string    body    支持的文本语言类型，目前只支持中文，默认为zh。
```

## 请求示例

```bash
hcloud NLP RunDependencyParser --cli-profile=profileName --project_id=value --text=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "words": [
    {
      "dependency_label": "subj",
      "head_word_id": 2,
      "id": 1,
      "word": "张三"
    },
    {
      "dependency_label": "root",
      "head_word_id": 0,
      "id": 2,
      "word": "买"
    },
    {
      "dependency_label": "obj",
      "head_word_id": 2,
      "id": 3,
      "word": "电脑"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
