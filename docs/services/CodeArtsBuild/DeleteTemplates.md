# DeleteTemplates

删除构建模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`DELETE /v3/templates/{{uuid}}/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --uuid
    required    string    path    uuid
```

## 请求示例

```bash
hcloud CodeArtsBuild DeleteTemplates --cli-profile=profileName --uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].favourite
    boolean    是否收藏模板
  result.[N].id
    string    数据库中id
  result.[N].uuid
    string    uuid
  result.[N].template.steps.[N].properties.{*}
    object    具体的构建步骤
  result.[N].template.steps.[N].module_id
    string    构建模块id
  result.[N].template.steps.[N].name
    string    构建模块名称
  result.[N].template.steps.[N].version
    string    构建版本
  result.[N].template.steps.[N].enable
    boolean    是否开启
  result.[N].type
    string    模板类别
  result.[N].public
    boolean    模板是否公开
  result.[N].name
    string    模板命名
  result.[N].create_time
    string    创建时间
  result.[N].domain_id
    string    domainId
  result.[N].weight
    number    权重
  result.[N].user_id
    string    用户id
  result.[N].user_name
    string    用户名
  result.[N].domain_name
    string    domain名字
  result.[N].scope
    string    模板范围，自定义模板默认为custom
  result.[N].description
    string    模板说明
  result.[N].tool_type
    string    构建工具类型，yaml构建还是action构建
  result.[N].intl_description
    object    intl说明
  result.[N].parameters.[N].name
    string    参数定义名，默认为hudson.model.StringParameterDefinition
  result.[N].parameters.[N].params.[N].name
    string    参数字段名
  result.[N].parameters.[N].params.[N].value
    string    参数字段值
  result.[N].parameters.[N].params.[N].limits.[N].disable
    string    是否生效，默认为"0"，为生效状态
  result.[N].parameters.[N].params.[N].limits.[N].display_name
    string    参数展示的名字
  result.[N].parameters.[N].params.[N].limits.[N].name
    string    参数名字
  result.[N].i18n
    object    i18n
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "error_message",
  "result": [
    {
      "create_time": "2023-11-08T14:27:26.796+00:00",
      "description": "example_description",
      "domain_id": "60056bab32fd450aa265b89428f425e06",
      "domain_name": "example_name",
      "favourite": true,
      "i18n": "i18n",
      "id": "654b9ace9da6c9407793a936",
      "intl_description": "example_description",
      "name": "example_name",
      "parameters": [
        "string"
      ],
      "public": "true",
      "scope": "custom",
      "template": {
        "steps": [
          "{ \"Properties\": {\n    \"image\": \"maven3.5.3-jdk8-open\",\n    \"settingMode\": \"auto\",\n    \"userPublicRepositories\": [],\n    \"userPrivateRepositories\": [],\n    \"pomMode\": \"no\",\n    \"releaseArtifact\": {\n        \"displayName\": \"\",\n        \"value\": \"\"\n    },\n    \"snapshotArtifact\": {\n        \"displayName\": \"\",\n        \"value\": \"\"\n    },\n    \"deal\": \"notDeal\",\n    \"ignoreTest\": false,\n    \"file\": \"**/TEST*.xml\",\n    \"junitCoverageSwitch\": false,\n    \"coverageReportPath\": \"**/site/jacoco\",\n    \"cacheOption\": \"cached\",\n    \"command\": \"# 功能：  打包\\n# 参数说明：\\n#\\t\\t-Dmaven.test.skip=true：跳过单元测试\\n#\\t\\t-U：每次构建检查依赖更新，可避免缓存中快照版本依赖不更新问题，但会牺牲部分性能\\n#\\t\\t-e -X ：打印调试信息，定位疑难构建问题时建议使用此参数构建\\n#\\t\\t-B：以batch模式运行，可避免日志打印时出现ArrayIndexOutOfBoundsException异常\\n# 使用场景： 打包项目且不需要执行单元测试时使用\\nmvn package -Dmaven.test.skip=true -U -e -X -B\\n\\n#功能：打包;执行单元测试，但忽略单元测试用例失败，每次构建检查依赖更新\\n#使用场景： 需要执行单元测试，且使用构建提供的单元测试报告服务统计执行情况\\n# 使用条件：在”单元测试“中选择处理单元测试结果，并正确填写测试结果文件路径\\n#mvn package -Dmaven.test.failure.ignore=true -U -e -X -B\\n\\n#功能：打包并发布依赖包到私有依赖库\\n#使用场景： 需要将当前项目构建结果发布到私有依赖仓库以供其它maven项目引用时使用\\n#注意事项： 此处上传的目标仓库为CodeArts私有依赖仓库，注意与软件发布仓库区分\\n#mvn deploy -Dmaven.test.skip=true -U -e -X -B\",\n    \"doCheck\": \"disable\",\n    \"dependencyProjectDir\": \"./\",\n    \"dependencySettings\": \"~/.m2/settings.xml\",\n    \"dependencyCheckParam\": \" \"\n}, \"module_id\": \"devcloud2018.codeci_action_20043.action\", \"name\": \"Maven构建\", \"version\": \"20231001.6\", \"enable\": true },\n"
        ]
      },
      "tool_type": "yaml",
      "type": "codeci",
      "user_id": "ae22fd035f354cfa8d82d3f1cdad0446",
      "user_name": "devcloud_123",
      "uuid": "96f24b5675864a37ba1d2b776d86d000",
      "weight": "0.0"
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
