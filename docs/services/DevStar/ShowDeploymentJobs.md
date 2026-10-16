# ShowDeploymentJobs

查询应用环境部署任务详情

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/applications/{{application_id}}/environments/{{environment_tag}}/deployment-jobs/detail`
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
  --environment_tag
    required    string    path    环境标识，从 [应用详情接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=DevStar&api=ShowApplication) 返回报文中的环境信息获取。
```

## 请求示例

```bash
hcloud DevStar ShowDeploymentJobs --cli-profile=profileName --application_id=value --environment_tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    部署任务编号
  job_id
    string    任务ID
  status
    integer    部署状态,-2：环境准备未就绪 -1 资源准备就绪 0 部署中 1：成功 2：失败
  address
    string    访问地址
  deploy_parameters
    string    部署参数
  time
    integer    部署耗时
  creator_name
    string    创建人
  created_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2021-06-19 07:19:53.0",
  "creator_name": "devstar_s00295975",
  "deploy_parameters": "{\"handler\":\"index.handler\",\"file_id\":\"12345678\",\"project_man_id\":\"508a92009c0f4d26bf225b7ea8ff1054\",\"function_urn\":\"urn:fss:cn-north-7:0746e5355400d4c62f84c00ec6e1cf04:function:default:func_y1ToYLjt:latest\",\"region_id\":\"cn-north-208\"}",
  "status": -1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.2002",
  "error_msg": "未知错误"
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
  "error_msg": "没有权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
