# CreateBuildJob

创建构建任务

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v3/jobs/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --arch
    required    string    body    使用机器的架构
  --job_name
    required    string    body    任务名称
  --project_id
    required    string    body    构建任务所在项目的ID
  --steps.[N].module_id
    required    string    body    构建模块id
  --steps.[N].name
    required    string    body    构建模块名称
  --auto_update_sub_module
    optional    string    body    是否自动更新子模块
  --build_config_type
    optional    string    body    构建的配置类型
  --build_if_code_updated
    optional    boolean    body    提交代码触发构建开关
  --flavor
    optional    string    body    执行机规格
  --group_id
    optional    string    body    任务分组id
  --host_type
    optional    string    body    host类型
  --parameters.[N].name
    optional    string    body    参数定义名，默认为hudson.model.StringParameterDefinition
  --parameters.[N].params.[N].limits.[N].disable
    optional    string    body    是否生效，默认为"0"，为生效状态
  --parameters.[N].params.[N].limits.[N].display_name
    optional    string    body    参数展示的名字
  --parameters.[N].params.[N].limits.[N].name
    optional    string    body    参数名字
  --parameters.[N].params.[N].name
    optional    string    body    参数字段名
  --parameters.[N].params.[N].value
    optional    string    body    参数字段值
  --scms.[N].branch
    optional    string    body    代码分支
  --scms.[N].build_type
    optional    string    body    构建类别
  --scms.[N].depth
    optional    string    body    克隆深度
  --scms.[N].enable_git_lfs
    optional    boolean    body    是否启用gitlfs
  --scms.[N].end_point_id
    optional    string    body    endpointId
  --scms.[N].group_name
    optional    string    body    仓库分组
  --scms.[N].is_auto_build
    optional    boolean    body    是否自动构建
  --scms.[N].repo_id
    optional    string    body    repo的id
  --scms.[N].repo_name
    optional    string    body    仓库名称
  --scms.[N].scm_type
    optional    string    body    仓库类别，Repo、Github等
  --scms.[N].source
    optional    string    body    source
  --scms.[N].url
    optional    string    body    代码仓地址
  --scms.[N].web_url
    optional    string    body    代码仓http地址
  --steps.[N].enable
    optional    boolean    body    是否开启
  --steps.[N].properties.{*}
    optional    object    body    具体的构建步骤
  --steps.[N].version
    optional    string    body    构建版本
  --timeout.limit
    optional    string    body    超时时间数值
  --timeout.unit
    optional    string    body    超时时间单位
  --triggers.[N].name
    optional    string    body    触发器类型
  --triggers.[N].parameters.[N].name
    optional    string    body    参数名称
  --triggers.[N].parameters.[N].value
    optional    string    body    参数值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild CreateBuildJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild CreateBuildJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "arch": "x86-64",
    "auto_update_sub_module": false,
    "build_config_type": "ACTION",
    "build_if_code_updated": false,
    "flavor": "2u8g",
    "group_id": "61cd2b1179a74c54853ca1da822dfe21",
    "host_type": "devcloud",
    "job_name": "jobname",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": [
              {
                "disable": "string",
                "display_name": "string",
                "name": "string"
              }
            ],
            "name": "name",
            "value": "codeBranch"
          }
        ]
      }
    ],
    "project_id": "a287e712be6c404ca26e5f69040fa12b",
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": 1,
        "enable_git_lfs": true,
        "end_point_id": "endpointId",
        "group_name": "wukong",
        "is_auto_build": true,
        "repo_id": 2131746215,
        "repo_name": "wukong",
        "scm_type": "codehub",
        "source": "source",
        "url": "git@codehub.git",
        "web_url": "https://codehub.devcloud/xxx"
      }
    ],
    "steps": [
      {
        "enable": true,
        "module_id": "devcloud2018.codeci_action_20043.action",
        "name": "Maven构建",
        "properties": {
          "{*}": "value"
        },
        "version": 20231001.6
      }
    ],
    "timeout": {
      "limit": 4,
      "unit": "hour"
    },
    "triggers": [
      {
        "name": "hudson.triggers.TimerTrigger",
        "parameters": [
          {
            "name": "codeBranch",
            "value": "master"
          }
        ]
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild CreateBuildJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.job_id
    string    构建任务ID
  status
    string    状态信息
  error
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "job_id": "db8467d972cc47f7a1bd2a3a3e77596a"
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
