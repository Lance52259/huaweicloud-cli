# RunClassification

针对广告领域的自动分类，判断是否是广告。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlu/classification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    待分析文本。文本编码要求为utf-8。
    限定400个字符以内，文本长度超过400个字符时，只检测前400个字符。
  --domain
    optional    integer    body    1 广告检测
```

## 请求示例

```bash
hcloud NLP RunClassification --cli-profile=profileName --project_id=value --content=value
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
    "confidence": 0.99997413,
    "content": "80ml*小宅屋*专用盗图可耻DERMATOLOGISTTESTED─臉部·身體均通用─100%物理性防曬適合敏感肌膚使用温和全護輕透防曬乳露得清http://xiaozhaiwu.taobao.comPA+++broadspectrumuva·uvbPUreSCREENTM小宅屋50+SPF★★★★★★★★★★SUNBLOCKLOTIONPURE-MILDUltraSheerNeutrogena乾爽、防水、防汗、不堵塞毛孔敏感性肌膚適用http://xiaozhaiwu.taobao.com小宅屋实拍正品保证PA50SPE",
    "label": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
