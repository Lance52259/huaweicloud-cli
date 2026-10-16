# RunPoem

根据用户的输入生成诗歌。
在使用本API之前， 需要您完成服务申请， 具体操作流程请参见[申请服务](https://support.huaweicloud.com/api-nlp/nlp_03_0004.html)章节。

- 云服务：NLP（NLP）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/nlg/poem`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --title
    required    string    body    诗歌标题，目前仅支持UTF-8编码，仅支持中文，长度为1-10
  --type
    required    integer    body    诗歌类型，取值如下：
    0：五言绝句；
    1：七言绝句；
    2：五言律诗；
    3：七言律诗；
  --acrostic
    optional    boolean    body    藏头诗，取值如下：
    取值为true，为藏头诗；
    取值为false，非藏头诗；
    默认取值为false。
```

## 请求示例

```bash
hcloud NLP RunPoem --cli-profile=profileName --project_id=value --title=value --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "poem": [
    "春色",
    "春来非是爱吟诗，诗是田园感物时。",
    "色动菜花成雅戏，声和箫索作新词。",
    "一腔古意少人会，千首奇言属自知。",
    "只有耕桑好顔子，年年岁岁赐金羁。"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
