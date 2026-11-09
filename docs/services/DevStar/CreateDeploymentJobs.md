# CreateDeploymentJobs

创建部署任务，并触发任务执行，当前只支持函数部署。
其中，报文中file_id为查询软件版本包接口返回版本包id;
handler为在函数部署方式下，入口函数名称，从应用代码中获取，格式为“包名.类名.函数名称”，例如：com.example.demo.APIGTrigger.handler。
也可以从应用详情接口返回结构template_deployment中直接获取。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/applications/{{application_id}}/environments/{{environment_tag}}/deployment-jobs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
  --environment_tag
    required    string    path    环境标识，从 [应用详情接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=DevStar&api=ShowApplication) 返回报文中的环境信息获取。
  --cci.image
    optional    string    body    软件包或者镜像地址
  --function.file_id
    optional    string    body    版本包id,使用历史版本包部署时需要
  --function.handler
    optional    string    body    函数入口
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar CreateDeploymentJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar CreateDeploymentJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cci": {
      "image": "swr.cn-north-7.xxx.com/xxx/app:1"
    },
    "function": {
      "file_id": "string",
      "handler": "string"
    }
  },
  "path": {
    "application_id": "value",
    "environment_tag": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar CreateDeploymentJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "address": "127.0.0.1:8080/index",
  "created_time": "2021-06-21T08:20:28.802Z",
  "creator_name": "xxx",
  "deploy_parameters": "xxx",
  "job_id": "Asaq1542",
  "status": 0,
  "time": 124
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
