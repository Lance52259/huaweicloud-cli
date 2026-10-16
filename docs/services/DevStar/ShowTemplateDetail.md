# ShowTemplateDetail

查询模板详情，推荐使用V3版本接口。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/templates/{{template_id}}`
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
    required    string    path    模板ID，通过查询模板列表接口可获取相应模板ID。
```

## 请求示例

```bash
hcloud DevStar ShowTemplateDetail --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板的id。
  title
    string    模板的名称。
  description
    string    模板的描述信息。
  region_id
    string    模板关联的region host id。
  repostory_id
    string    模板关联的repo id。
  code_url
    string    模板https下载路径。
  ssh_url
    string    模板ssh下载路径。
  project_uuid
    string    项目id。
  status
    integer    模板状态。
  properties.[N]
    array<object>    源数据信息：
    - key：元数据标识
    - defaultValue：用户输入值的默认值
    - isShow：前台界面组件是否展示该元数据
    - isProjectName：是否使用作为项目名称
    - label：前台界面组件展示名称
    - type：前台界面组件类型
    - helpText：前台界面组件帮助文本
    - readOnly：前台界面组件是否可修改
    - required：前台界面组件是否展示必填
    - regType：该元数据进行正则校验类型；简化模板编码使用
    - regPattern：该元数据对应js语法正则表达式
    - regTip：该元数据正则校验提示信息
    - visibleRule：该元数据可见规则
    - isRequired：是否必填
    - isReadOnly：是否只读
    - options：option对象集合
      - displayName：前台界面展示字符串
      - value：该选项值
    - eventOnchange：联动属性集合
      - associatedProperty：被关联Property的key值
      - associatedValue：被关联的value
    - fold：是否折叠
    - show：是否展示该Property
  dependencies.[N]
    array<object>    dependency信息：
    - id：依赖全局唯一标识
    - name：依赖展示名称
    - description：依赖展示描述
    - recommended：是否推荐使用该依赖
    - versionProperty：该依赖版本被关联Property的key值
    - versionRange：该依赖版本适用范围
    - groupName：分组名称
    - items：分组列表
  dependency_type
    string    dependency类型：
    - 0：分组
    - 1：不分组
    - null：无分组信息
  deployment
    object    部署信息：
    - param：参数对象
      - build：构建类型
      - runtime：函数运行时
      - handler：函数执行入口
      - outputFile：构建产物文件路径
    - target：部署环境
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-12-02T07:30:48Z",
  "creator": "",
  "creator_id": "",
  "dependencies": {
    "description": "Provides fast application restarts, LiveReload, and configurations for enhanced development experience.",
    "groupName": "",
    "id": "devtools",
    "items": [],
    "name": "Spring Boot DevTools",
    "recommended": false,
    "versionProperty": "",
    "versionRange": ""
  },
  "dependency_type": "0",
  "favorite_state": 0,
  "file_size": 229,
  "id": "b2fe2dce83b04efeaa8b99bb8d44d9c0",
  "is_static": 0,
  "maintainers": [],
  "nickname": "test",
  "platform_source": 1,
  "properties": {
    "defaultValue": "maven",
    "eventOnchange": [],
    "fold": false,
    "helpText": "Spring 项目的构建方式",
    "isProjectName": false,
    "isShow": true,
    "key": "buildType",
    "label": "项目构建方式",
    "options": {
      "displayName": "Maven Project",
      "value": "maven"
    },
    "projectName": false,
    "readonly": false,
    "regPattern": "^(maven|gradle)$",
    "regTip": "仅允许输入以下值：maven?gradle。 ",
    "required": false,
    "show": true,
    "type": "radio"
  },
  "score": 0,
  "status": 4,
  "store": 2,
  "store_info": "{\"relativePath\":\"b2fe2dce83b04efeaa8b99bb8d44d9c0/1606894254958\",\"hasRootDir\":false,\"rootDir\":null}",
  "tags": [],
  "title": "test1202",
  "topic": {
    "category_id": "6b14b2cdfcb111ea8b68fa163e6e3ea0",
    "category_name": "开发场景",
    "topic_id": "02fd707f006c11eb8b68fa163e6e3ea0",
    "topic_name": "Mobile"
  },
  "updated_at": "2020-12-02T07:30:48Z",
  "usage_count": 0,
  "view_count": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
