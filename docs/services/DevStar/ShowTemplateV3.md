# ShowTemplateV3

获取指定模板详情，包括模板id、名称、描述、作者、标签、上架时间等信息。


- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v3/templates/{{template_id}}`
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
  --template_id
    required    string    path    模板ID，通过查询模板列表接口可获取相应的模板ID。
```

## 请求示例

```bash
hcloud DevStar ShowTemplateV3 --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板id。
  title
    string    模板名称。
  description
    string    模板描述。
  creator_id
    string    模板创建者id。
  creator
    string    模板创建者，有别名返回别名。
  nickname
    string    模板创建者，有别名返回别名。
  score
    integer    模板评分（点赞数）。
  status
    integer    模板状态：
    - 0：审核中
    - 1：已上架
    - 2：未上架（已下架）
    - 3：未上架（合规检查不通过）
    - 4：未上架（待上架）
    - 5：已删除
  view_count
    integer    访问量。
  usage_count
    integer    引用量。
  created_at
    string    创建时间。
  updated_at
    string    更新时间。
  published_at
    string    上架时间。
  favorite_state
    integer    点赞状态：
    - 1：点赞
    - 0：未点赞
  maintainers.[N]
    array<string>    维护人账号名称
  platform_source
    integer    平台来源：
    - 0：codelabs
    - 1：devstar
  properties
    object    模板自定义参数列表。
  dependencies.[N]
    array<object>    dependency信息。
  dependency_type
    string    dependency类型：
    - '0'：非分组的依赖类型
    - '1'：分组依赖类型
  store
    integer    代码存储位置：
    - 0：codehub
    - 1：Obs
    - 2：efs
    - 3：网络公开代码仓
  store_info
    string    获取代码模版所需的信息。
  file_size
    integer    模板文件解压缩之后的大小(单位:KB)。
  deployment
    object    部署信息。
  is_static
    integer    动、静态代码模板标识：
    - 0：动态模板codetemplate
    - 1：静态模板codesample
  update_id
    string    模板关联更新态Id。
  topic.[N].topic_id
    string    topic的id。
  topic.[N].topic_name
    string    topic的名称。
  topic.[N].category_id
    string    topic对应的类别的id。
  topic.[N].category_name
    string    topic对应的类别的名称。
  tags.[N].id
    string    自定义标签id。
  tags.[N].name
    string    自定义标签名称。
  dependents.[N].name
    string    部署方式。
  dependents.[N].dependent_services.[N].name
    string    云服务名称。
  dependents.[N].dependent_services.[N].description
    string    描述。
  dependents.[N].dependent_services.[N].home_link
    string    首页链接。
  dependents.[N].dependent_services.[N].subscribe_link
    string    开通链接。
  dependents.[N].dependent_services.[N].subscribe_guide
    string    开通指导。
  dependents.[N].dependent_services.[N].type
    string    服务类型。
  dependents.[N].dependent_services.[N].reference_price
    string    参考价格。
  dependents.[N].dependent_services.[N].price_details_link
    string    价格详情链接。
  dependents.[N].dependent_services.[N].specifications
    object    规格,例如: {"cpu" : "0.5","ram" : 1GB}。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2019-09-20T18:20:30Z",
  "creator": "someone",
  "dependencies": [
    {
      "description": "",
      "groupName": "Developer Tools",
      "id": "",
      "items": [
        {
          "description": "Provides fast application restarts, LiveReload, and configurations for enhanced development experience.",
          "id": "devtools",
          "name": "Spring Boot DevTools",
          "recommended": false,
          "versionProperty": "",
          "versionRange": ""
        }
      ],
      "name": "",
      "recommended": false,
      "versionProperty": "",
      "versionRange": ""
    }
  ],
  "dependency_type": "1",
  "dependents": [
    {
      "dependent_services": [
        {
          "description": "对象存储服务",
          "home_link": "https://www.huaweicloud.com/product/obs.html",
          "name": "OBS",
          "price_details_link": "https://support.huaweicloud.com/productdesc-obs/obs_03_0211.html",
          "specifications": [
            {
              "cpu": "0.5"
            },
            {
              "ram": "1GB"
            }
          ],
          "subscribe_guide": "请跳转服务页面点击开通服务",
          "subscribe_link": "https://www.huaweicloud.com/product/obs.html",
          "type": "存储"
        }
      ],
      "name": "functiongraph"
    }
  ],
  "description": "软件开发云演示项目",
  "favorite_state": 0,
  "id": "12345678901234567890123456789012",
  "maintainers": [
    "devstar_s12345"
  ],
  "nickname": "小黑",
  "properties": [
    {
      "defaultValue": "angular",
      "eventOnchange": [],
      "helpText": "Name of the Project.",
      "isProjectName": false,
      "isShow": true,
      "key": "projectName",
      "label": "Project Name",
      "options": [],
      "projectName": false,
      "readOnly": false,
      "regPattern": "^[a-z0-9-_@/]{1,64}$",
      "regTip": "请输入1-64位数字、小写字母、中划线、下划线、斜线、@",
      "regType": "reg",
      "required": false,
      "show": true,
      "type": "text"
    }
  ],
  "published_at": "2019-11-20T13:26:39Z",
  "score": 9999,
  "status": 1,
  "store": 2,
  "store_info": {
    "hasRootDir": false,
    "relativePath": "00a25b276a54490db1258cdb32635db8/1596107175142"
  },
  "title": "DevCloud Demo1",
  "updated_at": "2019-11-20T13:22:30Z",
  "usage_count": 256,
  "view_count": 1432
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "id : 非法参数"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "该模板不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
