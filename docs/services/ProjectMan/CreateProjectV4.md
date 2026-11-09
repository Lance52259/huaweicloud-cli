# CreateProjectV4

创建项目

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/project`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_name
    required    string    body    项目名称
  --project_type
    required    string    body    项目类型 scrum, xboard(看板项目), basic, phoenix(凤凰项目)
  --description
    optional    string    body    项目描述
  --enterprise_id
    optional    string    body    项目要绑定的企业项目ID
  --source
    optional    string    body    项目来源
  --template_id
    optional    integer    body    用户创建的项目模板id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateProjectV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateProjectV4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "这是一个样例",
    "enterprise_id": "这是一个样例",
    "project_name": "初始化Demo",
    "project_type": "scrum",
    "source": "AGC",
    "template_id": 358
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateProjectV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_num_id
    integer    项目数字id
  project_id
    string    项目id
  project_name
    string    项目名
  description
    string    项目描述
  project_type
    string    项目类型
  user_num_id
    integer    创建者的数字id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "this is demo",
  "project_id": "2e76d6f0b2c5403796e36bf63c5d5561",
  "project_name": "testdemo",
  "project_num_id": 708168641,
  "project_type": "scrum",
  "user_num_id": 700145037
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "param error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
