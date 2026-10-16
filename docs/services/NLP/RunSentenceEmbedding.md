# RunSentenceEmbedding

输入句子，返回对应的句向量。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlp-fundamental/sentence-embedding`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sentences.[N]
    required    array<string>    body    文本列表，文本长度为1~512，列表大小为1~1000，文本编码为UTF-8。
  --domain
    optional    string    body    支持的领域类型，目前只支持通用领域，默认为general。
```

## 请求示例

1. 执行 `hcloud NLP RunSentenceEmbedding --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NLP RunSentenceEmbedding --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain": "value",
    "sentences": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud NLP RunSentenceEmbedding --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vectors": [
    -0.1331,
    0.0488,
    0.2441,
    0.2514,
    -0.6771,
    0.4782,
    0.6759,
    0.015,
    0.0064,
    -0.6326,
    0.3958,
    -0.6848,
    0.1118,
    -0.1391,
    0.4804,
    0.9294,
    0.1004,
    0.2414,
    0.2477,
    -0.8162,
    1.2052,
    -0.6719,
    -0.47,
    -0.1946,
    -0.0606,
    0.473,
    0.0247,
    -0.3857,
    1.1637,
    -0.6092,
    -0.5512,
    -0.2389,
    -0.2168,
    0.1673,
    -0.4124,
    -0.1196,
    -0.7147,
    1.1774,
    -0.8166,
    0.1285,
    -0.3136,
    0.4687,
    -0.5939,
    -0.4579,
    0.1857,
    0.049,
    -0.5936,
    -0.4554,
    -0.1878,
    0.017,
    -0.0833,
    -0.0731,
    0.298,
    0.0085,
    -0.6858,
    0.529,
    0.887,
    0.1772,
    -0.118,
    -0.7559,
    0.1995,
    -0.6415,
    0.3014,
    0.2061,
    0.9727,
    0.9089,
    0.1603,
    0.3773,
    -0.146,
    -0.6429,
    1.4808,
    -0.7797,
    -0.6061,
    -0.0854,
    -0.1324,
    0.3183,
    0.3378,
    -0.4552,
    1.4929,
    -0.7543,
    -0.6089,
    -0.1906,
    -0.1892,
    0.0628,
    -0.4675,
    -0.2478,
    -0.7632,
    1.1876,
    -1.0734,
    -0.0954,
    -0.2896,
    0.5757,
    -0.5601,
    -0.2595,
    0.3831,
    0.4729,
    -0.8736,
    -0.4378,
    -0.2519,
    0.0448
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
