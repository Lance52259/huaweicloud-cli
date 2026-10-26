# RunSegment

对文本进行分词和词性标注处理。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/segment`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待分词文本，长度为1~512，文本编码为UTF-8。
  --criterion
    optional    string    body    支持的分词规范。
    中文分词标准目前支持PKU（北大分词标准）、CTB（宾州中文树库标准），默认为PKU。
    英文分词标准默认为Penn TreeBank（宾州树库标准），不需要传入该参数。
  --lang
    optional    string    body    支持的文本语言类型，目前支持中文（zh）和英文（en），默认为中文。
  --pos_switch
    optional    integer    body    是否开启词性标注功能，1为开启，0为关闭，默认为关闭。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud NLP RunSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NLP RunSegment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "criterion": "value",
    "lang": "value",
    "pos_switch": 1,
    "text": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud NLP RunSegment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "words": [
    {
      "content": "今天",
      "pos": "t"
    },
    {
      "content": "天气",
      "pos": "n"
    },
    {
      "content": "真",
      "pos": "d"
    },
    {
      "content": "好",
      "pos": "a"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
