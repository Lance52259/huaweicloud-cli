# ShowJobConfig

获取构建任务详情

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{job_id}}/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --get_all_params
    optional    string    query    输入"true"或者"false"来控制返回参数是不是完整的
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobConfig --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.arch
    string    使用机器的架构
  result.project_id
    string    构建任务所在项目的ID
  result.job_name
    string    任务名称
  result.auto_update_sub_module
    string    是否自动更新子模块
  result.flavor
    string    执行机规格
  result.parameters.[N].name
    string    参数定义名，默认为hudson.model.StringParameterDefinition
  result.parameters.[N].params.[N].name
    string    参数字段名
  result.parameters.[N].params.[N].value
    string    参数字段值
  result.parameters.[N].params.[N].limits.[N].disable
    string    是否生效，默认为"0"，为生效状态
  result.parameters.[N].params.[N].limits.[N].display_name
    string    参数展示的名字
  result.parameters.[N].params.[N].limits.[N].name
    string    参数名字
  result.group_id
    string    任务分组id
  result.timeout.limit
    string    超时时间数值
  result.timeout.unit
    string    超时时间单位
  result.scms.[N].branch
    string    代码分支
  result.scms.[N].url
    string    代码仓地址
  result.scms.[N].repo_id
    string    repo的id
  result.scms.[N].web_url
    string    代码仓http地址
  result.scms.[N].scm_type
    string    仓库类别，Repo、Github等
  result.scms.[N].is_auto_build
    boolean    是否自动构建
  result.scms.[N].enable_git_lfs
    boolean    是否启用gitlfs
  result.scms.[N].build_type
    string    构建类别
  result.scms.[N].depth
    string    克隆深度
  result.scms.[N].end_point_id
    string    endpointId
  result.scms.[N].source
    string    source
  result.scms.[N].group_name
    string    仓库分组
  result.scms.[N].repo_name
    string    仓库名称
  result.steps.[N].properties.{*}
    object    具体的构建步骤
  result.steps.[N].module_id
    string    构建模块id
  result.steps.[N].name
    string    构建模块名称
  result.steps.[N].version
    string    构建版本
  result.steps.[N].enable
    boolean    是否开启
  result.host_type
    string    host类型
  result.build_config_type
    string    构建的配置类型
  result.build_if_code_updated
    boolean    提交代码触发构建开关
  result.triggers.[N].parameters.[N].name
    string    参数名称
  result.triggers.[N].parameters.[N].value
    string    参数值
  result.triggers.[N].name
    string    触发器类型
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "arch": "x86-64",
    "auto_update_sub_module": "false",
    "flavor": "2u8g",
    "host_type": "devcloud",
    "job_name": "oychap213i2",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": null,
            "name": "name",
            "value": "codeBranch"
          },
          {
            "limits": null,
            "name": "type",
            "value": "normalparam"
          },
          {
            "limits": null,
            "name": "defaultValue",
            "value": "master"
          },
          {
            "limits": null,
            "name": "description",
            "value": "Code branch, predefined parameters"
          },
          {
            "limits": null,
            "name": "deletion",
            "value": "false"
          },
          {
            "limits": null,
            "name": "defaults",
            "value": "true"
          },
          {
            "limits": null,
            "name": "staticVar",
            "value": "false"
          },
          {
            "limits": null,
            "name": "sensitiveVar",
            "value": "false"
          }
        ]
      }
    ],
    "project_id": "a287e712be6c404ca26e5f69040fa12b",
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": "1",
        "end_point_id": null,
        "is_auto_build": false,
        "repo_id": "2111746211",
        "scm_type": "codehub",
        "source": null,
        "url": "git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:soso-test00001/an.git",
        "web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111746211/home"
      }
    ],
    "steps": null
  },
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
