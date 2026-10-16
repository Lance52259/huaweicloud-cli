# RunTextModeration

分析并识别用户上传的文本内容是否有敏感内容（如色情、政治等），并将识别结果返回给用户

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/text`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。Moderation支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：[进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面,](tag:hc)[进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面,](tag:hk)单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用Moderation服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用Moderation服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用Moderation服务，账单的企业项目会被分类到"default"中。
  --data.text
    required    string    body    待检测文本，编码格式为“utf-8”，限定10000个字符以内，文本长度超过10000个字符时，只检测前10000个字符。
  --biz_type
    optional    string    body    自定义审核策略名称，可在控制台配置;如果请求参数中传了biz_type则优先使用biz_type,如果用户没传biz_type则event_type必须传。
  --categories.[N]
    optional    array<string>    body    文本审核场景，可选值如下：
    terrorism: 暴恐
    porn: 色情
    ban: 违禁
    abuse: 辱骂
    politics: 涉政
    ad: 广告
    当categories缺省或为空时，默认审核terrorism、porn、ban、abuse、ad。
  --data.language
    optional    string    body    支持检测的文本语言
  --event_type
    optional    string    body    事件类型。
    
    可选值如下：
    
    nickname: 昵称
    
    title: 标题
    
    article: 帖⼦
    
    comment: 评论
    
    barrage: 弹幕
    
    search: 搜索栏
    
    profile: 个⼈简介
  --glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义黑名单词库列表。自定义黑词库的创建和使用请参见[配置定义词库v3](https://support.huaweicloud.com/api-moderation/moderation_03_0097.html)。
  --white_glossary_names.[N]
    optional    array<string>    body    检测时使用的自定义白名单词库列表。自定义白词库的创建和使用请参见[配置定义词库v3](https://support.huaweicloud.com/api-moderation/moderation_03_0097.html)。
```

## 请求示例

1. 执行 `hcloud Moderation RunTextModeration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation RunTextModeration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "biz_type": "value",
    "categories": [
      {}
    ],
    "data": {
      "language": "value",
      "text": "value"
    },
    "event_type": "value",
    "glossary_names": [
      {}
    ],
    "white_glossary_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Moderation RunTextModeration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存
  result.suggestion
    string    审核结果是否通过。
    
    block：包含敏感信息，不通过
    
    pass：不包含敏感信息，通过
    
    review：需要人工复检
  result.label
    string    检测结果的标签。
    
    支持label列表如下：
    
    politics: 涉政
    
    terrorism: 暴恐
    
    porn: 色情
    
    ban: 违禁
    
    abuse: 辱骂
    
    ad: 广告
    
    ad_law: 广告法
    
    meaningless: ⽆意义
    
    customized：自定义（命中自定义词库中的关键词）
  result.details.[N].suggestion
    string    审核结果是否通过。
    
    block：包含敏感信息，不通过
    
    pass：不包含敏感信息，通过
    
    review：需要人工复检
  result.details.[N].label
    string    检测结果的标签。
    
    支持label列表如下：
    
    politics: 涉政
    
    terrorism: 暴恐
    
    porn: 色情
    
    ban: 违禁
    
    abuse: 辱骂
    
    ad: 广告
    
    ad_law: 广告法
    
    customized：自定义（命中自定义词库中的关键词）
  result.details.[N].confidence
    number    置信度，取值范围 0-1，值越⼤，可信度越⾼。
  result.details.[N].segments.[N].segment
    string    命中的风险片段。
  result.details.[N].segments.[N].glossary_name
    string    命中的自定义词库名称。
    
    命中自定义词库时，才会返回当前字段。
  result.details.[N].segments.[N].position.[N]
    array<integer>    命中的风险片段在文本中的位置，起始位置从0开始
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "58e7d9c7-3456-4ba1-80df-6f25506bc4df",
  "result": {
    "details": [
      {
        "confidence": 1,
        "label": "customized",
        "segments": [
          {
            "glossary_name": "zzz",
            "segment": "xxx"
          }
        ],
        "suggestion": "block"
      }
    ],
    "label": "customized",
    "suggestion": "block"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0011",
  "error_msg": "Lack the request parameter, or the request parameter is empty."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
