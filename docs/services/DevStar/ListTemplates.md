# ListTemplates

查询模板列表。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/templates/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --category.[N]
    optional    array<string>    body    模板分类数组。
  --has_notices
    optional    boolean    body    是否查询有消息的模板，默认查所有模板。
  --is_static
    optional    integer    body    动、静态代码模板标识：
    - 0：动态模板codetemplate
    - 1：静态模板codesample
  --keyword
    optional    string    body    搜索关键字，支持按名称和描述搜索，默认null。
  --label
    optional    string    body    标签：
    - all：全部
    - new：最新
    - hot：热门
    - recommend：推荐
  --limit
    optional    integer    body    每页的模板条数。
  --my_templates
    optional    boolean    body    是否查询用户自己创建的模板，默认查所有模板。
  --offset
    optional    integer    body    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --platform_source.[N]
    optional    array<integer>    body    平台来源：
    - 0：codelabs
    - 1：devstar
  --productshorts.[N]
    optional    array<string>    body    模板关联的云产品(产品短名)列表。
  --sort_dir.[N]
    optional    array<string>    body    指定排序使用升序还是降序。
    - asc 升序
    - desc 降序
  --sort_key.[N]
    optional    array<string>    body    排序字段。
  --status
    optional    integer    body    查所有模板时只处理上架的；查用户模板，需支持按状态查询，状态：
    - 0：审核中
    - 1：上架
    - 2：下架
    不传表示查所有的（默认）
  --status_array.[N]
    optional    array<integer>    body    模板状态数组。
  --tag_ids.[N]
    optional    array<string>    body    模板关联的自定义标签列表。
  --tag_names.[N]
    optional    array<string>    body    自定义标签名称。
  --types.[N]
    optional    array<integer>    body    模板类型：
    - 0：doc
    - 1：code
    - 2：pipeline
    - 3：devops
```

## 请求示例

1. 执行 `hcloud DevStar ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ListTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": [
      {}
    ],
    "has_notices": true,
    "is_static": 1,
    "keyword": "value",
    "label": "value",
    "limit": 1,
    "my_templates": true,
    "offset": 1,
    "platform_source": [
      {}
    ],
    "productshorts": [
      {}
    ],
    "sort_dir": [
      {}
    ],
    "sort_key": [
      {}
    ],
    "status": 1,
    "status_array": [
      {}
    ],
    "tag_ids": [
      {}
    ],
    "tag_names": [
      {}
    ],
    "types": [
      {}
    ]
  }
}
```

```bash
hcloud DevStar ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回模板的数量。
  invalid_count
    integer    返回关联了失效资源的模板数量。
  templates.[N].id
    string    模板id。
  templates.[N].title
    string    模板名。
  templates.[N].description
    string    模板描述。
  templates.[N].productshorts.[N]
    array<string>    产品短名。
  templates.[N].products.[N].id
    string    产品id。
  templates.[N].products.[N].productshort
    string    产品短名。
  templates.[N].products.[N].product_name
    string    产品名。
  templates.[N].products.[N].home_link
    string    首页链接。
  templates.[N].products.[N].api_link
    string    api调试链接。
  templates.[N].products.[N].sdk_link
    string    sdk下载链接。
  templates.[N].products.[N].doc_link
    string    文档链接。
  templates.[N].products.[N].logo_link
    string    logo链接。
  templates.[N].topic.[N].topic_id
    string    topic的id。
  templates.[N].topic.[N].topic_name
    string    topic的名称。
  templates.[N].topic.[N].category_id
    string    topic对应的类别的id。
  templates.[N].topic.[N].category_name
    string    topic对应的类别的名称。
  templates.[N].creator_id
    string    模板创建者id。
  templates.[N].creator
    string    模板创建者,有别名返回别名。
  templates.[N].nickname
    string    模板创建者,有别名返回别名。
  templates.[N].score
    integer    模板评分（点赞数）。
  templates.[N].label
    string    模板标签（new、hot等）。
  templates.[N].store
    integer    代码存储位置。
  templates.[N].store_info
    string    获取代码模版所需的信息。
  templates.[N].status
    integer    模板状态：
    - 0：审核中
    - 1：已上架
    - 2：未上架（已下架）
    - 3：未上架（合规检查不通过）
    - 4：未上架（待上架）
    - 5：已删除
  templates.[N].view_count
    integer    访问量。
  templates.[N].usage_count
    integer    引用量。
  templates.[N].created_at
    string    创建时间。
  templates.[N].updated_at
    string    更新时间。
  templates.[N].published_at
    string    模板上架时间。
  templates.[N].favorite_state
    integer    点赞状态：
    - 1：点赞
    - 0：未点赞
  templates.[N].tags.[N].id
    string    自定义标签id。
  templates.[N].tags.[N].name
    string    自定义标签名称。
  templates.[N].type
    integer    模板类型：
    - 0：doc
    - 1：code
    - 2：pipeline
    - 3：devops
    四种
  templates.[N].is_static
    integer    动、静态代码模板标识：
    - 0：动态模板codetemplate
    - 1：静态模板codesample
  templates.[N].maintainers.[N]
    array<string>    维护人账号名称。
  templates.[N].pipeline_template.id
    string    流水线模板的id。
  templates.[N].pipeline_template.name
    string    流水线模板的名称。
  templates.[N].pipeline_template.detail
    string    流水线模板的详细信息。
  templates.[N].platform_source
    integer    平台来源：
    - 0：codelabs
    - 1：devstar
  templates.[N].references.[N].title
    string    标题名称。
  templates.[N].references.[N].url
    string    链接地址。
  templates.[N].references.[N].type
    integer    关联类型。
  templates.[N].references.[N].productshort
    string    产品短名。
  templates.[N].references.[N].is_valid
    boolean    是否有效
  templates.[N].properties
    object    模板自定义参数列表。
  templates.[N].dependencies.[N]
    array<object>    dependency信息。
  templates.[N].dependency_type
    string    dependency类型。
  templates.[N].forum_id
    integer    关联论坛板块id。
  templates.[N].file_size
    integer    模板文件解压缩之后的大小(单位:KB)。
  templates.[N].deployment
    object    部署信息。
  templates.[N].update_id
    string    模板关联更新态Id。
  templates.[N].is_support_cloudide
    boolean    是否支持使用CloudIDE运行源码。
  templates.[N].has_notices
    boolean    是否有消息
  templates.[N].dependents.[N].name
    string    部署方式。
  templates.[N].dependents.[N].dependent_services.[N].name
    string    云服务名称。
  templates.[N].dependents.[N].dependent_services.[N].description
    string    描述。
  templates.[N].dependents.[N].dependent_services.[N].home_link
    string    首页链接。
  templates.[N].dependents.[N].dependent_services.[N].subscribe_link
    string    开通链接。
  templates.[N].dependents.[N].dependent_services.[N].subscribe_guide
    string    开通指导。
  templates.[N].dependents.[N].dependent_services.[N].type
    string    服务类型。
  templates.[N].dependents.[N].dependent_services.[N].reference_price
    string    参考价格。
  templates.[N].dependents.[N].dependent_services.[N].price_details_link
    string    价格详情链接。
  templates.[N].dependents.[N].dependent_services.[N].specifications
    object    规格,例如: {"cpu" : "0.5","ram" : 1GB}。
  templates.[N].dependent_services
    string    模板关联云服务。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "invalid_count": 0,
  "templates": [
    {
      "created_at": "2021-04-28T10:06:59Z",
      "description": "测试",
      "has_notices": false,
      "id": "8c114fbf458f44c9a432e93953e3c630",
      "is_support_cloudide": true,
      "label": "NEW",
      "nickname": "tester",
      "products": [],
      "productshorts": [
        "OBS"
      ],
      "published_at": "2021-04-28T10:07:16Z",
      "score": 0,
      "status": 1,
      "tags": [
        {
          "id": "1f8d42311349494785c630f6eb8a8602",
          "name": "Java"
        }
      ],
      "title": "测试",
      "topic": [
        {
          "category_id": "d79c4e0b1fc511ea8b68fa163e6e3ea0",
          "category_name": "模板来源",
          "topic_id": "ae54b863208f11ea8b68fa163e6e3ea0",
          "topic_name": "官方模板"
        },
        {
          "category_id": "bd3303f51fc411ea8b68fa163e6e3ea0",
          "category_name": "开发语言",
          "topic_id": "e95253901fca11ea8b68fa163e6e3ea0",
          "topic_name": "Java"
        }
      ],
      "updated_at": "2021-04-28T10:06:59Z",
      "usage_count": 0,
      "view_count": 2
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "TMDS.00001101",
  "error_msg": "非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
