# RunCodehubTemplateJob

使用CodeHub模板创建应用代码。

通过 Codehub 模板创建生成应用代码的任务，并将应用代码存储于指定的 CodeHub 仓库中或者生成代码压缩包，可以通过返回的任务 ID 查询相关任务状态。

- 接口鉴权方式
通过华为云服务获取的用户token。

- 代码生成位置
应用代码生成后的地址，目前支持codehub地址和压缩包下载地址。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/jobs/codehub`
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
  --application_name
    required    string    body    应用名称。
  --code_url
    required    string    body    代码存放的ssh地址。
  --region_id
    required    string    body    CodeHub 仓库所在的 Region ID：
    - 华南-广州：cn-south-1
    - 华东-上海二：cn-east-2
    - 华北-北京一：cn-north-1
    - 华北-北京四：cn-north-4
  --repo_type
    required    integer    body    - 0 - 将生成的应用代码存储于 repo_info 指定的 CodeHub 仓库中。
    - 1 - 将生成的应用代码存储到华为云，任务创建人可以通过 ExportApplicationCode 下载代码压缩包。
  --privately
    optional    boolean    body    仓库是否私有
  --properties.{*}
    optional    string    body    可以根据 template-metadata.json 获取动态参数 ID 以及规则。
  --repo_info.description
    optional    string    body    代码仓描述。
  --repo_info.gitignore
    optional    string    body    根据编程语言生成gitignore文件。
  --repo_info.license_id
    optional    integer    body    开源许可证id （0:默认）。
  --repo_info.member_permission
    optional    integer    body    是否允许项目内成员访问仓库：
    - 0：不允许
    - 1：允许
  --repo_info.name
    optional    string    body    代码仓的名称。
  --repo_info.project_id
    optional    string    body    项目id。
  --repo_info.readme_permission
    optional    integer    body    是否允许生成README文件：
    - 0：不允许
    - 1：允许
  --repo_info.region_id
    optional    string    body    区域id。
  --repo_info.visibility_level
    optional    integer    body    是否公开：
    - 0：私有
    - 20：公开只读
  --short_id
    optional    string    body    仓库短id
```

## 请求示例

1. 执行 `hcloud DevStar RunCodehubTemplateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar RunCodehubTemplateJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_name": "value",
    "code_url": "value",
    "privately": true,
    "properties": {
      "{*}": "value"
    },
    "region_id": "value",
    "repo_info": {
      "description": "value",
      "gitignore": "value",
      "license_id": 1,
      "member_permission": 1,
      "name": "value",
      "project_id": "value",
      "readme_permission": 1,
      "region_id": "value",
      "visibility_level": 1
    },
    "repo_type": 1,
    "short_id": "value"
  }
}
```

```bash
hcloud DevStar RunCodehubTemplateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务id。
  file_list.[N].file_path
    string    文件路径
  file_list.[N].file_name
    string    文件名称
  file_list.[N].file_type
    string    是否文件夹
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "j_zNvQCYTy"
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
