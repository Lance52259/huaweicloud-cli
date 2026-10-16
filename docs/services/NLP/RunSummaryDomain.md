# RunSummaryDomain

对文本生成摘要。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlg/summarization/domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    文本正文（目前仅支持UTF-8编码），长度不超过10000字。
  --lang
    optional    string    body    支持的文本语言类型，目前支持中文（zh）。
  --length_limit
    optional    number    body    生成摘要的长度限制。length_limit > 1，则返回结果为字数不小于该值且最接近该值的摘要。
    0 <= length_limit <= 1，则返回结果为长度百分比不小于该值且最接近该值的摘要。
  --title
    optional    string    body    文本标题（目前仅支持UTF-8编码），长度不超过1000字。
  --type
    optional    integer    body    支持的领域类型，取值如下（目前只支持通用领域），默认为通用领域：
    0：通用领域
```

## 请求示例

1. 执行 `hcloud NLP RunSummaryDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NLP RunSummaryDomain --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "lang": "value",
    "length_limit": 1,
    "title": "value",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud NLP RunSummaryDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary": "华为刀片式基站解决方案是华为在深入理解客户诉求基础上，引领业界的创新解决方案。该方案采用统一的模块化设计，实现基站主要元素如射频、基带、电源、电池、微波、传输的刀片化，不同模块间的任意快速拼装组合无缝拼装，能灵活安装在抱杆，铁塔，墙面或者屋顶，“0”站址无需机房机柜，使基站的安装像拼装乐高积木一样简单便捷。刀片式基站同时支持2G/3G/4G等多制式，在多频多模网络发展策略下可以高效利用宝贵的站点资源，大幅降低站点获取难度和减少站点租金，帮助运营商应对移动网络快速增长的容量需求。该奖项授予在技术研究、技术开发、技术创新、推广应用先进科学技术成果、促进高新技术产业化，以及完成重大科学技术工程、计划等过程中做出创造性贡献的中国公民和组织。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
