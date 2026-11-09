# RunDevstarTemplateJob

使用DevStar的模板创建应用代码。

通过 DevStar 模板创建生成应用代码的任务，并将应用代码存储于指定的 CodeHub 仓库中，可以通过返回的任务 ID 查询相关任务状态。

- 接口鉴权方式
通过华为云服务获取的用户token。

- 代码生成位置
应用代码生成后的地址，目前支持codehub地址和压缩包下载地址。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/jobs/template`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --template_id
    required    string    body    任务依赖的模板id
  --application_name
    optional    string    body    应用名称
  --project_name
    optional    string    body    应用名称
  --properties
    optional    object    body    应用的动态参数json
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
  --repo_type
    optional    integer    body    应用代码生成后的地址类型，目前支持0：codehub地址和1：压缩包下载地址
  --template_dependencies.[N]
    optional    array<string>    body    模板 dependency ID 集合
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar RunDevstarTemplateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar RunDevstarTemplateJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_name": "string",
    "project_name": "string",
    "properties": {},
    "repo_info": {
      "description": "string",
      "gitignore": "string",
      "license_id": 0,
      "member_permission": 0,
      "name": "string",
      "project_id": "string",
      "readme_permission": 0,
      "region_id": "string",
      "visibility_level": 0
    },
    "repo_type": 0,
    "template_dependencies": [
      {}
    ],
    "template_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar RunDevstarTemplateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
