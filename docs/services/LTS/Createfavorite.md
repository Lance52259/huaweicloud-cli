# Createfavorite

创建日志收藏

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/lts/favorite`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --favorite_resource_id
    required    string    body    收藏资源id
  --favorite_resource_type
    required    string    body    收藏资源类型
  --is_global
    required    boolean    body    是否支持全局化，必填true，否则创建不了收藏
  --log_group_id
    required    string    body    日志组id
  --log_stream_id
    required    string    body    日志流id
  --eps_id
    optional    string    body    企业项目id
  --log_group_name
    optional    string    body    日志组名称
  --log_stream_name
    optional    string    body    日志流名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS Createfavorite --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS Createfavorite --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "eps_id": "value",
    "favorite_resource_id": "value",
    "favorite_resource_type": "value",
    "is_global": true,
    "log_group_id": "value",
    "log_group_name": "value",
    "log_stream_id": "value",
    "log_stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS Createfavorite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": 1669018970929,
  "eps_id": "0",
  "favorite_resource_id": "f2fb0a2d-d4cd-4bc9-ac12-93c6d255883c",
  "favorite_resource_type": "LOG_STREAM",
  "is_global": true,
  "log_group_id": "d91fff37-9d10-47f1-85de-c2840724908f",
  "log_group_name": "lts-group-sgq1",
  "log_stream_id": "f2fb0a2d-d4cd-4bc9-ac12-93c6d255883c",
  "log_stream_name": "lts-topic-孙国庆test",
  "project_id": "2a473356cca5487f8373be891bffc1cf"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0603",
    "details": "group or stream not exist"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
