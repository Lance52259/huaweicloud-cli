# ShowApplicationV3

根据应用Id获取应用详情

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v3/applications/{{application_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud DevStar ShowApplicationV3 --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用id
  name
    string    应用名称
  description
    string    应用描述
  region_id
    string    区域id
  region_name
    string    区域名称
  project_id
    string    所属项目id
  project_name
    string    项目名称
  icon
    string    应用图标
  pipeline_creation_result.[N].pipeline.uuid
    string    DevStar系统生成的流水线UUID
  pipeline_creation_result.[N].pipeline.id
    string    CloudPipeline系统对应流水线ID
  pipeline_creation_result.[N].pipeline.name
    string    流水线名称
  pipeline_creation_result.[N].pipeline.url
    string    流水线地址
  pipeline_creation_result.[N].pipeline.last_running_status
    string    流水线最后一次运行状态,success:成功,failed:失败,running:运行中
  pipeline_creation_result.[N].task_id
    string    任务id
  pipeline_creation_result.[N].status
    string    任务状态, success:成功,failed:失败,creating:创建中,cancel:取消,pending:等待创建
  pipeline_creation_result.[N].failure_reason
    string    失败原因
  repository_creation_result.repository.uuid
    string    仓库uuid
  repository_creation_result.repository.id
    string    仓库id
  repository_creation_result.repository.name
    string    仓库名称
  repository_creation_result.repository.https_url
    string    仓库git的https下载地址
  repository_creation_result.repository.ssh_url
    string    仓库git的ssh下载地址
  repository_creation_result.repository.web_url
    string    仓库codehub内容浏览页面地址
  repository_creation_result.task_id
    string    任务id
  repository_creation_result.status
    string    任务状态, success:成功,failed:失败,creating:创建中
  repository_creation_result.failure_reason
    string    失败原因
  environment_creation_result.[N]
    array<string>    环境信息
  template_types.[N]
    array<string>    模板类型
  template_deployment
    string    模板部署信息
  deploy_type
    string    部署类型, function:函数部署,cci:cci容器部署,ServiceStage(Jar):ServiceStage jar包部署,ServiceStage(Docker):ServiceStage Docker容器部署,none不支持部署
  creator_name
    string    创建者名称
  created_at
    string    创建时间
  updated_at
    string    更新时间
  version
    string    应用版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2021-03-25T02:35:13Z",
  "creator_name": "张三",
  "deploy_type": "function",
  "description": "应用描述",
  "environment_creation_result": [
    "dev_env",
    "pre_env",
    "product_env"
  ],
  "icon": "应用图片",
  "id": "0633650ed8a7e69212eed4c348eb6b8d",
  "name": "应用名称",
  "pipeline_creation_result": [
    {
      "failure_reason": "",
      "pipeline": {
        "id": "0633650ed8a7e69212eed4c348eb6b8d"
      },
      "status": "success",
      "task_id": "j_zNvQCYTy"
    }
  ],
  "project_id": "2633650ed8a7e69212eed4c348eb6b8d",
  "project_name": "所属项目名称",
  "region_id": "cn-north-7",
  "region_name": "区域名称",
  "repository_creation_result": {
    "failure_reason": "",
    "repository": {
      "https_url": "https://codehub.alpha.devcloud.inhuawei.com/nizhiwei00001/AAAAAAA12231ewrefdsadsdfdssfs.git",
      "id": "0633650ed8a7e69212eed4c348eb6b8d",
      "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:nizhiwei00001/AAAAAAA12231ewrefdsadsdfdssfs.git"
    },
    "status": "success",
    "task_id": "j_zNvQCYTy"
  },
  "template_types": [
    "mobile"
  ],
  "updated_at": "2021-03-25T02:35:13Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "application_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "应用不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
