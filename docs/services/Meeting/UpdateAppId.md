# UpdateAppId

企业默认管理员修改企业应用

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v2/usg/acs/corp/app/{{app_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --app_id
    required    string    path    企业应用ID
  --app_name
    optional    string    body    企业应用名称
  --description
    optional    string    body    企业应用描述
  --status
    optional    integer    body    企业应用状态 
    * 0：正常 
    * 1：停用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateAppId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateAppId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "测试应用ID",
    "description": "测试应用ID使用",
    "status": 0
  },
  "path": {
    "app_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateAppId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_name
    string    企业应用名称
  app_id
    string    企业应用ID
  app_key
    string    企业应用appkey
  description
    string    企业应用描述
  create_time
    string    企业应用创建时间
  last_update_time
    string    最近修改时间
  status
    integer    企业应用状态 
    * 0：正常 
    * 1：停用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "130436e5b34d4859a87f667a2d626a83",
  "app_name": "企业应用测试",
  "create_time": "2024-06-28 19:13:07",
  "description": "测试使用",
  "last_update_time": "2024-06-28 20:13:07",
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
