# ListRepositoryTemplates

模板仓列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repository-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    string    query    **参数解释：**
    自动创建流水线。
    **约束限制：**
    不涉及
    **取值范围：**
    - SYSTEM,USER，个人和官方模板。
    - SYSTEM，官方模板。
    - USER，个人模板。
    **默认取值：**
    不涉及
  --date_order
    optional    string    query    **参数解释：**
    按照模板仓的创建时间进行排序。
    **约束限制：**
    不涉及
    **取值范围：**
    - up，升序。
    - down，降序。
    **默认取值：**
    不涉及
  --enter_type
    optional    string    query    **参数解释：**
    参赛类型。
    **约束限制：**
    不涉及
    **取值范围：**
    - AI。
    - 大数据。
    - 小程序。
    - 微服务。
    **默认取值：**
    不涉及
  --language
    optional    string    query    **参数解释：**
    编程语言。
    **约束限制：**
    不涉及
    **取值范围：**
    - ArkTS。
    - ASP.NET。
    - C。
    - C#。
    - C++。
    - Go。
    - Groovy。
    - HTML。
    - Java。
    - NodeJS。
    - OTHERS。
    - PHP。
    - Python。
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --pipeline
    optional    string    query    **参数解释：**
    是否支持自动创建流水线。
    **约束限制：**
    不涉及
    **取值范围：**
    - SupportPipeline，支持自动创建流水线。
    - UnsupportedPipeline 不支持自动创建流水线。
    **默认取值：**
    不涉及
  --platform
    optional    string    query    **参数解释：**
    应用类型。
    **约束限制：**
    不涉及
    **取值范围：**
    - Android。
    - Console。
    - HarmonyOS。
    - OTHERS。
    - REST API。
    - ServiceStage。
    - Web网站。
    - 图形用户界面。
    **默认取值：**
    不涉及
  --project_id
    optional    string    query    **参数解释：**
    项目的32位uuid，项目唯一标识，通过[[查询项目列表](https://support.huaweicloud.com/api-projectman/ListProjectsV4.html)](tag:hws)[[查询项目列表](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[查询项目列表](https://support.huaweicloud.com/intl/zh-cn/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[查询项目列表](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    当该参数不为空时，仅返回当前项目下符合搜索条件的模板仓
    **取值范围：**
    字符串长度32。
    **取值范围：**
    不涉及
  --search
    optional    string    query    **参数解释：**
    查询关键字，按模板仓标题搜索。
    **约束限制：**
    不涉及
    **取值范围：**
    字符串长度0至50。
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "date_order": "value",
    "enter_type": "value",
    "language": "value",
    "limit": 1,
    "offset": 1,
    "pipeline": "value",
    "platform": "value",
    "project_id": "value",
    "search": "value",
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "brief_introduction": "A Hello World applet compiled based on Spring boot",
    "created_at": "2021-06-07T13:18:38Z",
    "creator_name": "CodeArts",
    "description": "A Hello World applet compiled based on Spring boot",
    "https_url": "https://example.com/demo_group_name/javaWebDemo.git",
    "language": "Java",
    "liked_times": 0,
    "name": "Java Web Demo",
    "repository_id": 10015,
    "repository_name": "javaWebDemo",
    "system": true,
    "tags": [
      "Java",
      "Web网站",
      "SupportPipeline"
    ],
    "used_times": 2976
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEV-23-50527",
  "error_msg": "仓库不存在或仓库已被删除"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
