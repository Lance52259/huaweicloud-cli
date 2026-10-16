# RunAspectSentimentAdvance

属性级情感分析（高级版），针对手机、汽车领域的用户评论进行属性级情感分析。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlu/aspect-sentiment/advance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    待分析文本。文本编码要求为utf-8，仅支持中文。 限定4096个字符以内，建议文本长度300个字符以内。
  --type
    required    integer    body    取值如下：
    1 手机领域
    2 汽车领域
```

## 请求示例

```bash
hcloud NLP RunAspectSentimentAdvance --cli-profile=profileName --project_id=value --content=value --type=1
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
      "aspect_category": "动力",
      "confidence": 0.997,
      "label": 0
    },
    {
      "aspect_category": "内饰",
      "confidence": 0.998,
      "label": 0
    },
    {
      "aspect_category": "操控",
      "confidence": 0.998,
      "label": 0
    },
    {
      "aspect_category": "舒适性",
      "confidence": 0.994,
      "label": 0
    }
  ],
  "confidence": 1,
  "content": "1、2档动力很肉，会抖。2、2档难挂，最怕半坡等红绿灯熄火。3、方向盘打死会有很大的异响，倒车最明显。4、踩油门很硬，而且踩下去很难走动，必须要用力大脚踩进去才把转速提上来。5、后备箱不能遥控开启。6、内饰接缝很是不整齐，而且用料很差。7、车内的音响设备太落后了，中控的cd机既然还不带usb播放功能。8、钥匙不好看太小气。9、锁车不会自动升车窗。先喷这么多，以后想起来再喷。",
  "label": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
