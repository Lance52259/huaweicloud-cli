# ListExtensions

查询插件列表

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/marketplace/extension/extensionquery`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --filters.[N].page_number
    required    integer    body    页码
  --filters.[N].page_size
    required    integer    body    分页大小
  --flags
    required    integer    body    插件flag;通过传递flag参数来进行过滤或其他操作。flag的基础数字是2\4\8\16;传递的参数只能是这四个数字加法组合而成数字
    利用它们之间二进制的运算获取的值进行其他操作.比如6=0110=0010+0100也就是2和4的集合flags
  --filters.[N].criteria.[N].filter_type
    optional    integer    body    过滤类型
    - 1 按插件Tag过滤
    - 2 按diplayName过滤
    - 3 按publisherId过滤
    - 4 按插件Id过滤
    - 5 按插件分类过滤
    - 7 按照作者名.插件名过滤
    - 8 按Target（客户端）过滤
    - 10 按关键字（客户端输入的）过滤
    - 12 根据flags传入的值来进行过滤,eg:flags=2name就排除flags=2的插件.
    - 13 根据flags传入的值来进行过滤,eg:flags=2name就查询出flags=2的插件
    - 18 按publisherName过滤
    - 19 按publisherDisplayName过滤
    - 102 按照插件状态排除插件
    - 103 按照插件状态过滤出插件
    - 107 supportIdeInfo
    - 108 根据插件ids查询
  --filters.[N].criteria.[N].value
    optional    string    body    过滤类型对应字段名称
  --filters.[N].sort_by
    optional    integer    body    排序字段.
    - 1 修改日期
    - 2 插件名称
    - 3 插件作者名称
  --filters.[N].sort_order
    optional    integer    body    排序顺序.
    - 1 升序
    - 2 降序
```

## 请求示例

1. 执行 `hcloud CloudIDE ListExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE ListExtensions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filters": [
      {
        "criteria": [
          {
            "filter_type": 1,
            "value": "value"
          }
        ],
        "page_number": 1,
        "page_size": 1,
        "sort_by": 1,
        "sort_order": 1
      }
    ],
    "flags": 1
  }
}
```

```bash
hcloud CloudIDE ListExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].extensions.[N].extension_id
    string    插件id
  results.[N].extensions.[N].extension_name
    string    插件名称
  results.[N].extensions.[N].display_name
    string    插件显示名称
  results.[N].extensions.[N].flags
    integer    插件flag;通过传递flag参数来进行过滤或其他操作。flag的基础数字是2\4\8\16;传递的参数只能是这四个数字加法组合而成的数字
    利用它们之间二进制的运算获取的值进行其他操作.比如6=0110=0010+0100也就是2和4的集合flags
  results.[N].extensions.[N].last_updated
    string    更新时间
  results.[N].extensions.[N].published_date
    string    上传时间
  results.[N].extensions.[N].release_date
    string    发布时间
  results.[N].extensions.[N].short_description
    string    插件描述
  results.[N].extensions.[N].tags.[N]
    array<string>    插件标签
  results.[N].extensions.[N].tag_all_list.[N]
    array<string>    所有标签
  results.[N].extensions.[N].publisher.publisher_id
    string    发布者id
  results.[N].extensions.[N].publisher.publisher_name
    string    发布者名称
  results.[N].extensions.[N].publisher.display_name
    string    发布者展示名
  results.[N].extensions.[N].publisher.publisher_status
    string    插件作者状态
    - DISABLED 验证不通过
    - VERIFIED 验证通过
  results.[N].extensions.[N].publisher.email
    string    发布者邮箱
  results.[N].extensions.[N].publisher.web_url
    string    网页url
  results.[N].extensions.[N].publisher.open
    boolean    是否开源
  results.[N].extensions.[N].arch.[N]
    array<string>    系统架构
  results.[N].extensions.[N].target
    string    安装目标
  results.[N].extensions.[N].categories.[N]
    array<string>    插件分类
  results.[N].extensions.[N].category_all_list.[N]
    array<string>    全部分类列表
  results.[N].extensions.[N].publish_manager.publisher_id
    string    发布者id
  results.[N].extensions.[N].publish_manager.publisher_name
    string    发布者名称
  results.[N].extensions.[N].publish_manager.display_name
    string    发布者展示名
  results.[N].extensions.[N].publish_manager.publisher_status
    string    插件作者状态
    - DISABLED 验证不通过
    - VERIFIED 验证通过
  results.[N].extensions.[N].publish_manager.email
    string    发布者邮箱
  results.[N].extensions.[N].publish_manager.web_url
    string    网页url
  results.[N].extensions.[N].publish_manager.open
    boolean    是否开源
  results.[N].extensions.[N].status
    string    插件状态 
    - INIT 上传插件的第一个版本
    - NORMAL 插件有审核通过的版本
    - OFFLINE 插件下线
    - ABANDONED 上传废弃
    - GRAYED 灰度插件
  results.[N].extensions.[N].validate_status
    string    插件审核状态 
    - NONE 审核结束
    - VALIDATING 审核中
  results.[N].extensions.[N].install_count
    integer    下载量
  results.[N].extensions.[N].average_star
    number    平均评星值
  results.[N].extensions.[N].identifier
    string    插件唯一标识内部插件市场保留
  results.[N].extensions.[N].support_os.[N]
    array<string>    插件支持的操作系统
  results.[N].extensions.[N].support_ide
    integer    插件支持的ide
  results.[N].extensions.[N].support_ide_info
    string    插件支持的ide名称
  results.[N].extensions.[N].versions.[N].id
    string    插件版本id
  results.[N].extensions.[N].versions.[N].version
    string    插件版本号
  results.[N].extensions.[N].versions.[N].version_ranking
    integer    版本排序
  results.[N].extensions.[N].versions.[N].status
    string    插件版本状态
    - INIT 待发布
    - VALIDATING 审核中
    - REJECTED 审核拒绝
    - PUBLISHED 插件上架
    - OFFLINE 插件下线
    - ABANDONED 废弃
    - GRAY_INIT 灰度审核
    - GRAYED 灰度发布
    - GRAY_REJECTED 灰度拒绝
  results.[N].extensions.[N].versions.[N].version_status
    string    插件状态
    - INIT 待发布
    - VALIDATING 审核中
    - REJECTED 审核拒绝
    - PUBLISHED 插件上架
    - OFFLINE 插件下线
    - ABANDONED 废弃
    - GRAY_INIT 灰度审核
    - GRAYED 灰度发布
    - GRAY_REJECTED 灰度拒绝
  results.[N].extensions.[N].versions.[N].asset_uri
    string    资源文件url
  results.[N].extensions.[N].versions.[N].last_updated
    string    更新时间
  results.[N].extensions.[N].versions.[N].files.[N].asset_type
    string    资源类型
  results.[N].extensions.[N].versions.[N].files.[N].source
    string    资源地址
  results.[N].extensions.[N].versions.[N].validate_message
    string    插件审核信息
  results.[N].extensions.[N].versions.[N].version_validate_status
    string    插件审核状态
    - NONE 无
    - UPLOADING 上传中
    - VALIDATING 系统审核
    - OFFLINING 用户申请下线
    - ONLINING 用户申请上线
    - UMS_VALIDATING 发布商审核中
  results.[N].extensions.[N].versions.[N].display_name
    string    插件展示名称
  results.[N].extensions.[N].versions.[N].description
    string    插件描述
  results.[N].extensions.[N].versions.[N].min_ide_version
    string    插件支持ide版本
  results.[N].extensions.[N].versions.[N].max_ide_version
    string    支持的最大版本
  results.[N].extensions.[N].versions.[N].version_date
    string    发布时间
  results.[N].extensions.[N].versions.[N].preview
    boolean    是否预览
  results.[N].extensions.[N].versions.[N].extension_pack
    string    包含插件列表
  results.[N].extensions.[N].versions.[N].extension_dependencies
    string    依赖插件列表
  results.[N].extensions.[N].versions.[N].created_at
    string    创建时间
  results.[N].extensions.[N].versions.[N].support_ide
    integer    支持的ide编码
  results.[N].extensions.[N].versions.[N].repo_url
    string    插件包源码仓
  results.[N].extensions.[N].versions.[N].help_page
    string    帮助页面
  results.[N].extensions.[N].versions.[N].website
    string    产品首页
  results.[N].extensions.[N].versions.[N].issue_link
    string    问题链接
  results.[N].extensions.[N].versions.[N].asset_size
    integer    插件大小
  results.[N].extensions.[N].versions.[N].depends.[N]
    array<string>    依赖插件
  results.[N].extensions.[N].versions.[N].property_list.[N].id
    integer    id
  results.[N].extensions.[N].versions.[N].property_list.[N].property_name
    string    参数名
  results.[N].extensions.[N].versions.[N].property_list.[N].property_value
    string    参数值
  results.[N].extensions.[N].versions.[N].property_list.[N].extension_version_id
    string    插件版本id
  results.[N].extensions.[N].versions.[N].property_list.[N].created_at
    string    创建时间
  results.[N].extensions.[N].versions.[N].property_list.[N].updated_at
    string    更新时间
  results.[N].extensions.[N].versions.[N].uploader
    string    版本发布者
  results.[N].extensions.[N].versions.[N].extension_id
    string    插件id
  results.[N].extensions.[N].validate_result
    string    插件审核结果
  results.[N].extensions.[N].extension_statistics.install
    integer    下载量
  results.[N].extensions.[N].extension_statistics.stars
    number    评星
  results.[N].extensions.[N].preview
    boolean    是否支持预览
  results.[N].extensions.[N].ext_info.extension_id
    string    插件id
  results.[N].extensions.[N].ext_info.repo_url
    string    源码仓地址
  results.[N].extensions.[N].ext_info.help_page
    string    帮助页面
  results.[N].extensions.[N].ext_info.website
    string    产品首页
  results.[N].extensions.[N].ext_info.issue_link
    string    问题链接
  results.[N].extensions.[N].ext_info.show_previews
    boolean    是否支持预览
  results.[N].extensions.[N].ext_info.created_at
    string    创建时间
  results.[N].extensions.[N].ext_info.updated_at
    string    更新时间
  results.[N].extensions.[N].platform
    string    安装目标
  results.[N].extensions.[N].check_result.status
    string    解析状态
  results.[N].extensions.[N].check_result.errors.[N].code
    string    解析结果码
  results.[N].extensions.[N].check_result.errors.[N].message
    string    解析结果信息
  results.[N].extensions.[N].check_result.extension_version_compare
    string    插件版本信息
  results.[N].extensions.[N].gray_version_count
    integer    灰度版本数量
  results.[N].extensions.[N].extension_owner
    string    插件作者
  results.[N].result_metadata.[N].metadata_type
    string    元数据类型
  results.[N].result_metadata.[N].metadata_items.[N].{*}
    object    元数据列表数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "extensions": [
        {
          "arch": [
            "x86",
            "arm"
          ],
          "average_star": 4.6,
          "categories": [
            "backgroud",
            "color"
          ],
          "category_all_list": [
            "backgroud",
            "color",
            "script"
          ],
          "check_result": {
            "status": "success"
          },
          "display_name": "backgroudcolor_setting",
          "ext_info": {
            "extension_id": "d45648941sadsadsa_hdsa",
            "help_page": "www.help.page.com",
            "issue_link": "www.problem.com",
            "repo_url": "www.xxxcodehub.com",
            "show_previews": false,
            "website": "www.index.com"
          },
          "extension_id": "d45648941sadsadsa_hdsa",
          "extension_name": "plugin_for_CodeArtsIDEOnline",
          "extension_owner": "huaweistaff",
          "extension_statistics": {
            "install": 10000,
            "stars": 5
          },
          "flags": 8,
          "identifier": "marketplace_plugin",
          "install_count": 5000,
          "last_updated": "2022-08-31 00:00:00",
          "platform": "/opt/**",
          "preview": false,
          "publish_manager": {
            "display_name": "color-modify",
            "email": "xxx@huawei.com",
            "open": true,
            "publisher_id": 123456,
            "publisher_name": "code-huawei",
            "publisher_status": "VERIFIED",
            "web_url": "www.xxx.huawei.com"
          },
          "published_date": "2022-08-29 00:00:00",
          "publisher": {
            "display_name": "color-modify",
            "email": "xxx@huawei.com",
            "open": true,
            "publisher_id": 123456,
            "publisher_name": "code-huawei",
            "publisher_status": "VERIFIED",
            "web_url": "www.xxx.huawei.com"
          },
          "release_date": "2022-09-06 00:00:00",
          "short_description": "插件的简要描述",
          "status": "NORMAL",
          "support_ide": 3,
          "support_ide_info": "CodeArtsIDEOnline",
          "support_os": [
            "win",
            "mac os",
            "linux"
          ],
          "tag_all_list": [
            "color",
            "extension",
            "enhancer"
          ],
          "tags": [
            "color",
            "extention"
          ],
          "target": "CodeArts IDE Online",
          "validate_status": "NONE",
          "versions": [
            {
              "asset_uri": "www.xxx.com",
              "id": "d45648132313",
              "last_updated": "2022-08-31 00:00:00",
              "status": "PUBLISHED",
              "version": "version_one",
              "version_ranking": 10000,
              "version_status": "PUBLISHED"
            }
          ]
        }
      ],
      "result_metadata": [
        {
          "metadata_items": [
            {
              "key": "value"
            },
            {
              "uuid": "uuid"
            }
          ],
          "metadata_type": ".ts"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
